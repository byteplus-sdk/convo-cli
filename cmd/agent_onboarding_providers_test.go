// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"convo-cli/internal/config"
	"convo-cli/internal/errs"
)

func TestRuntimeProvidersKeepModuleCredentialsSeparate(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "legacy-id")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "legacy-secret")
	t.Setenv("ASR_AWS_ACCESS_KEY_ID", "asr-id")
	t.Setenv("ASR_AWS_SECRET_ACCESS_KEY", "asr-secret")
	t.Setenv("TTS_AWS_ACCESS_KEY_ID", "tts-id")
	t.Setenv("TTS_AWS_SECRET_ACCESS_KEY", "tts-secret")
	t.Setenv("LLM_AWS_ACCESS_KEY_ID", "bedrock-id")
	t.Setenv("LLM_AWS_SECRET_ACCESS_KEY", "bedrock-secret")
	voice := map[string]any{
		"ASRConfig": map[string]any{"Provider": "Amazon", "ProviderParams": map[string]any{}},
		"TTSConfig": map[string]any{"Provider": "Amazon", "ProviderParams": map[string]any{}},
		"LLMConfig": map[string]any{"Provider": "Amazon", "ModelName": "amazon.nova-pro-v1:0", "Region": "us-west-2"},
	}
	if err := hydrateOtherRuntimeProviders(voice, false); err != nil {
		t.Fatal(err)
	}
	for _, module := range []string{"ASR", "TTS"} {
		params := voice[module+"Config"].(map[string]any)["ProviderParams"].(map[string]any)
		want := "asr"
		if module == "TTS" {
			want = "tts"
		}
		if params["ID"] != want+"-id" || params["Secret"] != want+"-secret" {
			t.Fatalf("%s credentials: %#v", module, params)
		}
	}
	llm := voice["LLMConfig"].(map[string]any)
	if llm["AccessKeyId"] != "bedrock-id" || llm["SecretAccessKey"] != "bedrock-secret" || llm["APIKey"] != nil {
		t.Fatalf("Bedrock credentials: %#v", llm)
	}
}

func TestSetupRuntimeHydratesSelectedModuleReferences(t *testing.T) {
	t.Setenv("LOCAL_ASR_KEY", "fixture-asr-key")
	t.Setenv("LOCAL_TTS_KEY", "fixture-tts-key")
	t.Setenv("LOCAL_MODEL_KEY", "fixture-model-key")
	cfg := config.Default("test", "voice-agent", "web")
	cfg.Onboarding = config.NewOnboarding(cfg)
	cfg.Onboarding.ASR = config.OnboardingModule{Provider: "seed", AuthMode: "api-key", Credentials: map[string]string{"ApiKey": "${LOCAL_ASR_KEY}"}}
	cfg.Onboarding.TTS = config.OnboardingModule{Provider: "seed", AuthMode: "api-key", Credentials: map[string]string{"ApiKey": "${LOCAL_TTS_KEY}"}}
	cfg.Onboarding.LLM = config.OnboardingModule{Provider: "openai", Credentials: map[string]string{"APIKey": "${LOCAL_MODEL_KEY}"}}
	voice := map[string]any{
		"ASRConfig": map[string]any{"Provider": "BytePlus", "ProviderParams": map[string]any{"AppId": "old-app", "AccessToken": "old-token"}},
		"TTSConfig": map[string]any{"Provider": "BytePlus", "ProviderParams": map[string]any{"app": map[string]any{"appid": "old-app", "token": "old-token"}, "audio": map[string]any{"voice_type": "selected-voice"}}},
		"LLMConfig": map[string]any{"Provider": "OpenAI", "ModelName": "gpt-4o-mini"},
	}
	if err := hydrateOnboardingRuntime(context.Background(), cfg, voice); err != nil {
		t.Fatal(err)
	}
	asr := voice["ASRConfig"].(map[string]any)["ProviderParams"].(map[string]any)
	tts := voice["TTSConfig"].(map[string]any)["ProviderParams"].(map[string]any)
	if asr["ApiKey"] != "fixture-asr-key" || asr["AppId"] != nil || asr["AccessToken"] != nil {
		t.Fatal("ASR authentication differs from setup")
	}
	app := tts["app"].(map[string]any)
	if app["apikey"] != "fixture-tts-key" || app["appid"] != nil || app["token"] != nil {
		t.Fatal("TTS authentication differs from setup")
	}
	if voice["LLMConfig"].(map[string]any)["APIKey"] != "fixture-model-key" {
		t.Fatal("LLM authentication differs from setup")
	}
	if tts["audio"].(map[string]any)["voice_type"] != "selected-voice" {
		t.Fatal("voice selection changed")
	}
	llm := voice["LLMConfig"].(map[string]any)
	llm["Url"] = "https://unconfigured.example.com/v1/chat/completions"
	if err := hydrateOnboardingRuntime(context.Background(), cfg, voice); err == nil {
		t.Fatal("accepted an endpoint outside the saved setup")
	}
	llm["Url"] = "https://api.openai.com/v1/chat/completions"
	voice["LLMConfig"].(map[string]any)["Provider"] = "Amazon"
	if err := hydrateOnboardingRuntime(context.Background(), cfg, voice); err == nil {
		t.Fatal("accepted a provider outside the saved setup")
	}
}

func TestRuntimeExtensionTTSUsesDocumentedProvider(t *testing.T) {
	for _, tc := range []struct{ provider, key string }{
		{"Elevenlabs", "ELEVENLABS_API_KEY"},
		{"minimax_bidirection", "MINIMAX_API_KEY"},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			t.Setenv("TTS_"+tc.key, "scoped-key")
			t.Setenv(tc.key, "legacy-key")
			params := map[string]any{"VoiceID": "selected-voice"}
			voice := map[string]any{"TTSConfig": map[string]any{"Provider": tc.provider, "ProviderParams": params}}
			if err := hydrateOtherRuntimeProviders(voice, false); err != nil {
				t.Fatal(err)
			}
			if params["APIKey"] != "scoped-key" || params["VoiceID"] != "selected-voice" {
				t.Fatalf("TTS credentials: %#v", params)
			}
		})
	}
}

func TestSpeechPreflightAcceptsSeedAPIKey(t *testing.T) {
	credential := "fixture-seed-key"
	previous := speechPreflightHTTP
	t.Cleanup(func() { speechPreflightHTTP = previous })
	speechPreflightHTTP = &http.Client{Transport: speechCheckTransport(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("X-Api-Key") != credential || req.Header.Get("X-Api-App-Key") != "" || req.Header.Get("X-Api-Access-Key") != "" {
			t.Fatal("unexpected speech authentication headers")
		}
		digest := sha1.Sum([]byte(req.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		return &http.Response{StatusCode: http.StatusSwitchingProtocols, Header: http.Header{
			"Upgrade": {"websocket"}, "Sec-Websocket-Accept": {base64.StdEncoding.EncodeToString(digest[:])},
		}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	for kind, params := range map[string]map[string]any{
		"ASR": {"ApiKey": credential, "ApiResourceId": "volc.seedasr.sauc.duration"},
		"TTS": {"app": map[string]any{"apikey": credential}, "ResourceId": "seed-tts-2.0"},
	} {
		if err := checkSpeechAccess(context.Background(), kind, map[string]any{"ProviderParams": params}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSpeechPreflightUsesSameASR2EndpointForSetupAndRuntime(t *testing.T) {
	previous := speechPreflightHTTP
	t.Cleanup(func() { speechPreflightHTTP = previous })
	credential := "fixture"
	speechPreflightHTTP = &http.Client{Transport: speechCheckTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/api/v3/sauc/bigmodel_async" {
			t.Errorf("ASR2 endpoint=%s", req.URL.Path)
		}
		if req.Header.Get("X-Api-Key") != credential || req.Header.Get("X-Api-Resource-Id") != "volc.seedasr.sauc.duration" {
			t.Fatal("ASR2 request credentials or resource differ")
		}
		digest := sha1.Sum([]byte(req.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		return &http.Response{StatusCode: http.StatusSwitchingProtocols, Header: http.Header{"Upgrade": {"websocket"}, "Sec-Websocket-Accept": {base64.StdEncoding.EncodeToString(digest[:])}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	setup := map[string]any{"Provider": "BytePlus", "ProviderParams": map[string]any{"ApiKey": credential, "ApiResourceId": "volc.seedasr.sauc.duration", "StreamMode": 2}}
	raw, err := json.Marshal(setup)
	if err != nil {
		t.Fatal(err)
	}
	var runtime map[string]any
	if err := json.Unmarshal(raw, &runtime); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		provider map[string]any
	}{{"setup int", setup}, {"runtime float64", runtime}} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkSpeechAccess(context.Background(), "ASR", tc.provider); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSpeechPreflightRetainsSafeConnectionFailure(t *testing.T) {
	previous := speechPreflightHTTP
	t.Cleanup(func() { speechPreflightHTTP = previous })
	credential := "fixture"
	speechPreflightHTTP = &http.Client{Transport: speechCheckTransport(func(_ *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("connection closed using %s", credential)
	})}
	err := checkSpeechAccess(context.Background(), "TTS", map[string]any{"ProviderParams": map[string]any{"app": map[string]any{"apikey": credential}, "ResourceId": "seed-tts-2.0"}})
	typed, ok := errs.As(err)
	if !ok || typed.Details["module"] != "TTS" || typed.Details["endpoint"] != "https://voice.ap-southeast-1.bytepluses.com/api/v3/tts/bidirection" || typed.Details["failure_kind"] != "network" {
		t.Fatalf("connection evidence missing: %v", err)
	}
	if strings.Contains(typed.Error(), credential) || !strings.Contains(typed.Error(), "connection closed") || typed.Details["cause_type"] == nil {
		t.Fatal("connection cause was lost or leaked a credential")
	}
}

func TestOnboardingRuntimeReusesResourceCredentials(t *testing.T) {
	t.Setenv("BYTEPLUS_ACCESS_KEY_ID", "fixture-ak")
	t.Setenv("BYTEPLUS_SECRET_ACCESS_KEY", "fixture-sk")
	t.Setenv("REVIEW_ASR_TOKEN", "cached-speech-token")
	t.Setenv("REVIEW_MODEL_KEY", "cached-model-key")
	t.Setenv("REVIEW_OTHER_KEY", "fixture-provider-key")
	previous := authHTTPClient
	t.Cleanup(func() { authHTTPClient = previous })
	for _, provider := range []string{"seed", "modelark"} {
		t.Run(provider, func(t *testing.T) {
			calls := 0
			authHTTPClient = &http.Client{Transport: resourceRecoveryTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: 403, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"ResponseMetadata":{"Error":{"Code":"AccessDenied","Message":"resource credential lookup denied"}}}`))}, nil
			})}
			cfg := config.Default("review", "voice-agent", "web")
			cfg.Onboarding = config.NewOnboarding(cfg)
			cfg.Onboarding.ASR = config.OnboardingModule{Provider: "amazon", Credentials: map[string]string{"ID": "${REVIEW_OTHER_KEY}", "Secret": "${REVIEW_OTHER_KEY}"}}
			cfg.Onboarding.LLM = config.OnboardingModule{Provider: "openai", Credentials: map[string]string{"APIKey": "${REVIEW_OTHER_KEY}"}}
			cfg.Onboarding.TTS = config.OnboardingModule{Provider: "openai", Credentials: map[string]string{"APIKey": "${REVIEW_OTHER_KEY}"}}
			voice := map[string]any{
				"ASRConfig": map[string]any{"Provider": "Amazon", "ProviderParams": map[string]any{}},
				"LLMConfig": map[string]any{"Provider": "OpenAI"},
				"TTSConfig": map[string]any{"Provider": "OpenAI", "ProviderParams": map[string]any{}},
			}
			if provider == "seed" {
				cfg.Onboarding.ASR = config.OnboardingModule{Provider: "seed", AuthMode: "application", AppID: "speech-app", Credentials: map[string]string{"AccessToken": "${REVIEW_ASR_TOKEN}"}}
				voice["ASRConfig"] = map[string]any{"Provider": "BytePlus", "ProviderParams": map[string]any{}}
			} else {
				cfg.Onboarding.LLM = config.OnboardingModule{Provider: "modelark", EndpointID: "model-endpoint", APIKeyID: "key-resource", Credentials: map[string]string{"APIKey": "${REVIEW_MODEL_KEY}"}}
				voice["LLMConfig"] = map[string]any{"Provider": "BytePlus", "EndPointId": "model-endpoint"}
			}
			err := hydrateOnboardingRuntime(context.Background(), cfg, voice)
			if err != nil || calls != 0 {
				t.Fatalf("saved usable credential was not reused: provider=%s lookups=%d err=%v", provider, calls, err)
			}
		})
	}
}

func TestOnboardingRuntimeUsesRequestedFeatureState(t *testing.T) {
	t.Setenv("REVIEW_OTHER_KEY", "fixture-provider-key")
	t.Setenv("REVIEW_AVATAR_KEY", "fixture-avatar-key")
	t.Setenv("REVIEW_SEARCH_KEY", "fixture-search-key")
	cfg := config.Default("review", "voice-agent", "web")
	cfg.Onboarding = config.NewOnboarding(cfg)
	cfg.Onboarding.ASR = config.OnboardingModule{Provider: "amazon", Credentials: map[string]string{"ID": "${REVIEW_OTHER_KEY}", "Secret": "${REVIEW_OTHER_KEY}"}}
	cfg.Onboarding.LLM = config.OnboardingModule{Provider: "openai", Credentials: map[string]string{"APIKey": "${REVIEW_OTHER_KEY}"}}
	cfg.Onboarding.TTS = config.OnboardingModule{Provider: "openai", Credentials: map[string]string{"APIKey": "${REVIEW_OTHER_KEY}"}}
	cfg.Onboarding.Avatar = config.OnboardingAvatar{Enabled: false, Provider: "Akool", AvatarID: "saved-avatar", Credentials: map[string]string{"APIKey": "${REVIEW_AVATAR_KEY}"}}
	cfg.Onboarding.Features.WebSearch = config.OnboardingWebSearch{Enabled: false, AgentID: "saved-agent", Credentials: map[string]string{"APIKey": "${REVIEW_SEARCH_KEY}"}}
	voice := map[string]any{
		"ASRConfig":            map[string]any{"Provider": "Amazon", "ProviderParams": map[string]any{}},
		"LLMConfig":            map[string]any{"Provider": "OpenAI"},
		"TTSConfig":            map[string]any{"Provider": "OpenAI", "ProviderParams": map[string]any{}},
		"AvatarConfig":         map[string]any{"Enabled": true, "Provider": "Akool", "ProviderParams": map[string]any{"AvatarId": "saved-avatar"}},
		"WebSearchAgentConfig": map[string]any{"Enable": true, "ParamsString": "{}"},
	}
	if err := hydrateOnboardingRuntime(context.Background(), cfg, voice); err != nil {
		t.Fatal(err)
	}
	avatar := voice["AvatarConfig"].(map[string]any)["ProviderParams"].(map[string]any)
	search := voice["WebSearchAgentConfig"].(map[string]any)
	if avatar["ApiKey"] != "fixture-avatar-key" || search["APIKey"] != "fixture-search-key" {
		t.Fatalf("enabled runtime features lack saved credentials: avatar_key_present=%t search_key_present=%t", avatar["ApiKey"] != nil, search["APIKey"] != nil)
	}
	var params map[string]any
	if json.Unmarshal([]byte(search["ParamsString"].(string)), &params) != nil || params["bot_id"] != "saved-agent" || params["stream"] != true || search["FunctionName"] != "WebSearch" {
		t.Fatal("search re-enablement lost its saved agent and function settings")
	}
	cfg.Onboarding.Avatar.Enabled = true
	cfg.Onboarding.Features.WebSearch.Enabled = true
	voice["AvatarConfig"].(map[string]any)["Enabled"] = false
	search["Enable"] = false
	delete(avatar, "ApiKey")
	delete(search, "APIKey")
	if err := hydrateOnboardingRuntime(context.Background(), cfg, voice); err != nil {
		t.Fatal(err)
	}
	if avatar["ApiKey"] != nil || search["APIKey"] != nil {
		t.Fatal("disabled runtime features received credentials")
	}
}

func TestOnboardingRuntimeKeepsEditedModelEndpoint(t *testing.T) {
	t.Setenv("BYTEPLUS_ACCESS_KEY_ID", "fixture-ak")
	t.Setenv("BYTEPLUS_SECRET_ACCESS_KEY", "fixture-sk")
	t.Setenv("REVIEW_OTHER_KEY", "fixture-provider-key")
	previous := authHTTPClient
	t.Cleanup(func() { authHTTPClient = previous })
	authHTTPClient = &http.Client{Transport: resourceRecoveryTransport(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"Result":{"ApiKey":"test-key"}}`))}, nil
	})}
	cfg := config.Default("review", "voice-agent", "web")
	cfg.Onboarding = config.NewOnboarding(cfg)
	cfg.Onboarding.ASR = config.OnboardingModule{Provider: "amazon", Credentials: map[string]string{"ID": "${REVIEW_OTHER_KEY}", "Secret": "${REVIEW_OTHER_KEY}"}}
	cfg.Onboarding.LLM = config.OnboardingModule{Provider: "modelark", EndpointID: "saved-endpoint", APIKeyID: "key-resource", Credentials: map[string]string{"APIKey": "${REVIEW_OTHER_KEY}"}}
	cfg.Onboarding.TTS = config.OnboardingModule{Provider: "openai", Credentials: map[string]string{"APIKey": "${REVIEW_OTHER_KEY}"}}
	llm := map[string]any{"Provider": "BytePlus", "EndPointId": "edited-endpoint"}
	voice := map[string]any{
		"ASRConfig": map[string]any{"Provider": "Amazon", "ProviderParams": map[string]any{}},
		"LLMConfig": llm,
		"TTSConfig": map[string]any{"Provider": "OpenAI", "ProviderParams": map[string]any{}},
	}
	if err := hydrateOnboardingRuntime(context.Background(), cfg, voice); err != nil {
		t.Fatal(err)
	}
	if llm["EndPointId"] != "edited-endpoint" {
		t.Fatalf("runtime model edit silently replaced: got=%v", llm["EndPointId"])
	}
}
