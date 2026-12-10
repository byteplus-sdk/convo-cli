// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"testing"

	"convo-cli/internal/errs"
)

func readyOnboarding() *Config {
	c := Default("agent", "voice-agent", "web")
	c.RTC.AppID = "app"
	c.Onboarding = NewOnboarding(c)
	o := c.Onboarding
	o.ASR = OnboardingModule{Provider: "seed", AuthMode: "api-key", Version: "2.0", Language: "en-US", Credentials: map[string]string{"ApiKey": "${ASR_KEY}"}}
	o.LLM = OnboardingModule{Provider: "modelark", EndpointID: "ep-1", APIKeyID: "12", ToolCalls: true, Vision: true}
	o.TTS = OnboardingModule{Provider: "seed", AuthMode: "api-key", Version: "2.0", Voice: "en_female_stokie_uranus_bigtts", Credentials: map[string]string{"ApiKey": "${TTS_KEY}"}}
	return c
}

func TestOnboardingRequestOfficialVoiceContract(t *testing.T) {
	c := readyOnboarding()
	o := c.Onboarding
	o.Avatar = OnboardingAvatar{Enabled: true, Provider: "Akool", AvatarID: "avatar", Credentials: map[string]string{"APIKey": "${AKOOL_API_KEY}"}}
	o.Features.MCP = []OnboardingMCP{{Name: "knowledge", URL: "https://example.com/sse", Tools: []string{"lookup"}}}
	o.Features.WebSearch = OnboardingWebSearch{Enabled: true, AgentID: "echo-1", Credentials: map[string]string{"APIKey": "${ASKECHO_KEY}"}}
	o.Features.BusinessTools = []map[string]any{{"type": "function", "function": map[string]any{"name": "booking", "parameters": map[string]any{"type": "object"}}}}
	o.Features.ToolHandlerURL = "https://example.com/tools"
	o.Features.Credentials = map[string]string{"ServerMessageSignature": "${TOOL_SIGNATURE}"}
	o.Advanced.Agent = map[string]any{"ServerMessageURLForRTS": "https://example.com/events", "AnsMode": 2}
	o.Advanced.Credentials = map[string]string{"ServerMessageSignatureForRTS": "${EVENT_SIGNATURE}"}
	request, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	if request["TaskId"] != c.RTC.UserID || request["UserId"] != nil {
		t.Fatalf("identity fields: %#v", request)
	}
	agent := request["AgentConfig"].(map[string]any)
	if agent["UserID"] != c.Agent.UserID || agent["TargetUserID"].([]any)[0] != c.RTC.UserID || agent["WelcomeMessage"] != o.Welcome {
		t.Fatalf("AgentConfig: %#v", agent)
	}
	voice := request["Config"].(map[string]any)
	if voice["SubtitleConfig"].(map[string]any)["SubtitleMode"] != float64(1) {
		t.Fatalf("Akool subtitles: %#v", voice)
	}
	mcp := voice["LLMConfig"].(map[string]any)["MCP"].([]any)[0].(map[string]any)
	if mcp["InterestedTools"] == nil || mcp["AllowedTools"] != nil {
		t.Fatalf("MCP tools: %#v", mcp)
	}
	fc := voice["FunctionCallingConfig"].(map[string]any)
	if fc["ServerMessageUrl"] != o.Features.ToolHandlerURL || fc["FunctionCallURL"] != nil {
		t.Fatalf("function callback: %#v", fc)
	}
	search := voice["WebSearchAgentConfig"].(map[string]any)
	var params map[string]any
	if json.Unmarshal([]byte(search["ParamsString"].(string)), &params) != nil || params["stream"] != true || params["bot_id"] != "echo-1" {
		t.Fatalf("search: %#v", search)
	}
	raw, _ := json.Marshal(request)
	for _, forbidden := range []string{"${", "APIKey", "ApiKey", "apikey", "AccessToken", "ServerMessageSignature", "credentials"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("public request contains %s: %s", forbidden, raw)
		}
	}
}

func TestWebOnboardingSubtitleModes(t *testing.T) {
	for _, mode := range []int{0, 1, 2, 3} {
		c := readyOnboarding()
		c.Onboarding.Features.SubtitleMode = &mode
		request, err := c.OnboardingRequest()
		if mode == 2 {
			typed, ok := errs.As(err)
			if !ok || typed.Param != "onboarding.features.subtitle_mode" || typed.Details["platform"] != "web" || typed.Details["recommended_mode"] != 1 {
				t.Fatalf("word highlighting capability: %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		voice := request["Config"].(map[string]any)
		if voice["SubtitleConfig"].(map[string]any)["SubtitleMode"] != float64(mode) {
			t.Fatalf("saved subtitle mode %d differs from request", mode)
		}
	}
	c := readyOnboarding()
	mode := 2
	c.Onboarding.Features.SubtitleMode = &mode
	c.Onboarding.Features.Subtitles = false
	request, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	subtitles := request["Config"].(map[string]any)["SubtitleConfig"].(map[string]any)
	if subtitles["SubtitleMode"] != float64(2) || subtitles["DisableRTSSubtitle"] != true {
		t.Fatal("disabled subtitles lost their saved mode")
	}
	c.Onboarding.Avatar = OnboardingAvatar{Enabled: true, Provider: "Akool", AvatarID: "avatar", Credentials: map[string]string{"APIKey": "${KEY}"}}
	if _, err := c.OnboardingRequest(); err == nil {
		t.Fatal("Akool accepted a saved mode other than 1")
	}
}

func TestWebSubtitleModesRequireActiveTTS(t *testing.T) {
	for _, mode := range []int{0, 1, 3} {
		c := readyOnboarding()
		c.Onboarding.Features.SubtitleMode = &mode
		c.Onboarding.Advanced.TTS = map[string]any{"AutoActive": false}
		request, err := c.OnboardingRequest()
		if mode != 3 {
			if err == nil {
				t.Fatalf("subtitle mode %d accepted inactive TTS", mode)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if request["Config"].(map[string]any)["TTSConfig"].(map[string]any)["AutoActive"] != false {
			t.Fatal("inactive TTS choice differs from request")
		}
	}
}

func TestOnboardingProviderRequestMatrix(t *testing.T) {
	for _, tc := range []struct {
		name, kind      string
		module          OnboardingModule
		provider, field string
	}{
		{"Amazon ASR", "asr", OnboardingModule{Provider: "amazon", Region: "us-west-2", Language: "en-US", Credentials: map[string]string{"ID": "${AK}", "Secret": "${SK}"}}, "Amazon", "Language"},
		{"Google ASR v1", "asr", OnboardingModule{Provider: "google-v1", Language: "en-US", Model: "latest_short", Credentials: map[string]string{"CredentialsJSON": "${JSON}"}}, "Google", "Language"},
		{"Google ASR v2", "asr", OnboardingModule{Provider: "google-v2", Language: "en-US", Model: "chirp_3", RecognizerPath: "projects/p/locations/l/recognizers/r", Credentials: map[string]string{"CredentialsJSON": "${JSON}"}}, "GoogleV2", "RecognizerPath"},
		{"Gateway ASR", "asr", OnboardingModule{Provider: "gateway", URL: "wss://example.com/asr", Credentials: map[string]string{"APIKey": "${KEY}"}}, "ai_gateway", ""},
		{"OpenAI LLM", "llm", OnboardingModule{Provider: "openai", Model: "gpt-4o", Credentials: map[string]string{"APIKey": "${KEY}"}}, "OpenAI", "ModelName"},
		{"Google LLM", "llm", OnboardingModule{Provider: "google", Model: "gemini-2.5-flash", Credentials: map[string]string{"APIKey": "${KEY}"}}, "Google", "Url"},
		{"Bedrock LLM", "llm", OnboardingModule{Provider: "bedrock", Model: "amazon.nova", Region: "us-west-2", Credentials: map[string]string{"AccessKeyId": "${AK}", "SecretAccessKey": "${SK}"}}, "Amazon", "Region"},
		{"Custom LLM", "llm", OnboardingModule{Provider: "custom", Model: "model", URL: "https://example.com/chat", Credentials: map[string]string{"APIKey": "${KEY}"}}, "", "Mode"},
		{"OpenAI TTS", "tts", OnboardingModule{Provider: "openai", Model: "tts-1", Voice: "alloy", Credentials: map[string]string{"APIKey": "${KEY}"}}, "OpenAI", "Voice"},
		{"Amazon TTS", "tts", OnboardingModule{Provider: "amazon", Voice: "Matthew", Language: "en-US", Region: "us-west-2", Credentials: map[string]string{"ID": "${AK}", "Secret": "${SK}"}}, "Amazon", "VoiceID"},
		{"Google TTS", "tts", OnboardingModule{Provider: "google", Voice: "en-US-Chirp3-HD-Aoede", Language: "en-US", Credentials: map[string]string{"CredentialsJSON": "${JSON}"}}, "Google", "VoiceSelection"},
		{"Gateway TTS", "tts", OnboardingModule{Provider: "gateway", Voice: "voice", URL: "wss://example.com/tts", Credentials: map[string]string{"APIKey": "${KEY}"}}, "ai_gateway", "Voice"},
		{"ElevenLabs TTS", "tts", OnboardingModule{Provider: "elevenlabs", Model: "eleven_flash_v2_5", Voice: "voice", Credentials: map[string]string{"APIKey": "${KEY}"}}, "Elevenlabs", "ModelID"},
		{"MiniMax TTS", "tts", OnboardingModule{Provider: "minimax", Model: "speech-2.8-turbo", Voice: "voice", Credentials: map[string]string{"APIKey": "${KEY}"}}, "minimax_bidirection", "Model"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := readyOnboarding()
			*c.Onboarding.Module(tc.kind) = tc.module
			request, err := c.OnboardingRequest()
			if err != nil {
				t.Fatal(err)
			}
			voice := request["Config"].(map[string]any)
			module := voice[strings.ToUpper(tc.kind)+"Config"].(map[string]any)
			if module["Provider"] != tc.provider && !(tc.provider == "" && module["Provider"] == nil) {
				t.Fatalf("provider: %#v", module)
			}
			params := module
			if tc.kind != "llm" {
				params = module["ProviderParams"].(map[string]any)
			}
			if tc.field != "" && params[tc.field] == nil {
				t.Fatalf("missing official %s: %#v", tc.field, params)
			}
			if tc.kind == "tts" && tc.module.Provider == "gateway" && params["VoiceID"] != nil {
				t.Fatalf("gateway field: %#v", params)
			}
		})
	}
}

func TestOnboardingRealtimeRequestUsesSeparateOfficialContract(t *testing.T) {
	c := readyOnboarding()
	o := c.Onboarding
	o.Mode = "realtime"
	temperature := 0.8
	o.Realtime = OnboardingModule{Provider: "openai", Voice: "alloy", Temperature: &temperature, TurnDetection: map[string]any{"Type": "server_vad", "SilenceDurationMs": 200}, Credentials: map[string]string{"APIKey": "${REALTIME_KEY}"}}
	r, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	if r["Config"] != nil {
		t.Fatalf("unexpected cascading config: %#v", r)
	}
	llm := r["LLMConfig"].(map[string]any)
	if llm["Provider"] != "openai" || llm["Voice"] != "alloy" || llm["Instructions"] != o.Role || llm["Temperature"] != 0.8 || llm["Token"] != nil || llm["Model"] != nil || llm["Url"] != nil {
		t.Fatalf("Realtime contract: %#v", llm)
	}
	if r["AgentConfig"].(map[string]any)["UserId"] != c.Agent.UserID {
		t.Fatalf("Realtime identity: %#v", r)
	}
}

func TestOnboardingValidationKeepsCapabilitiesAndSecretsExplicit(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Onboarding)
		field  string
	}{
		{"literal credential", func(o *Onboarding) { o.ASR.Credentials["ApiKey"] = "secret" }, "asr.credentials.ApiKey"},
		{"unsupported provider", func(o *Onboarding) { o.TTS.Provider = "invented" }, "tts.provider"},
		{"vision capability", func(o *Onboarding) {
			o.LLM.Vision = false
			o.Features.Vision = true
			o.Features.VisionSource = "camera"
		}, "llm.vision"},
		{"tool capability", func(o *Onboarding) {
			o.LLM.ToolCalls = false
			o.Features.MCP = []OnboardingMCP{{Name: "kb", URL: "https://example.com/sse", Tools: []string{"lookup"}}}
		}, "llm.tool_calls"},
		{"avatar subtitles", func(o *Onboarding) {
			v := 0
			o.Avatar = OnboardingAvatar{Enabled: true, Provider: "Akool", AvatarID: "avatar", Credentials: map[string]string{"APIKey": "${KEY}"}}
			o.Features.SubtitleMode = &v
		}, "features.subtitle_mode"},
		{"budget conflict", func(o *Onboarding) { o.Advanced.LLM = map[string]any{"MaxTokens": 100, "MaxCompletionTokens": 200} }, "advanced.llm"},
		{"unverified advanced", func(o *Onboarding) { o.Advanced.ASR = map[string]any{"DenoiseConfig": true} }, "advanced.asr.DenoiseConfig"},
		{"advanced credential", func(o *Onboarding) {
			o.Advanced.TTS = map[string]any{"ProviderParams": map[string]any{"APIKey": "secret"}}
		}, "advanced.tts.ProviderParams"},
		{"encoded credential", func(o *Onboarding) { o.Advanced.ASR = map[string]any{"SeedASRParameters": `{"ApiKey":"secret"}`} }, "advanced.asr.SeedASRParameters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := readyOnboarding()
			tc.change(c.Onboarding)
			_, err := c.OnboardingRequest()
			typed, ok := errs.As(err)
			if !ok || typed.Param != "onboarding."+tc.field {
				t.Fatalf("validation=%v, expected %s", err, tc.field)
			}
		})
	}
}

func TestOnboardingThirdPartySearchAndYAMLRoundTrip(t *testing.T) {
	c := readyOnboarding()
	o := c.Onboarding
	o.LLM = OnboardingModule{Provider: "openai", Model: "gpt-4o", ToolCalls: true, Credentials: map[string]string{"APIKey": "${OPENAI_KEY}"}}
	o.Features.WebSearch = OnboardingWebSearch{Enabled: true, AgentID: "echo", Credentials: map[string]string{"APIKey": "${SEARCH_KEY}"}}
	if _, err := c.OnboardingRequest(); err != nil {
		t.Fatal(err)
	}
	path := Path(t.TempDir())
	if err := Save(c, path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Onboarding.LLM.Credentials["APIKey"] != "${OPENAI_KEY}" || loaded.Onboarding.LLM.Provider != "openai" {
		t.Fatalf("round trip: %#v", loaded.Onboarding)
	}
	if _, err := loaded.OnboardingRequest(); err != nil {
		t.Fatal(err)
	}
}

func TestSafeOnboardingValueScrubsGenericCredentials(t *testing.T) {
	value := map[string]any{"authorization": "private", "servermessagesignature": "private", "AppKey": "private", "SecretKey": "private", "ClientSecret": "private", "nested": []any{map[string]any{"credentials": map[string]any{"ID": "private"}, "voice": "alloy"}}, "encoded": `{"authorization":"private","model":"public"}`}
	raw, _ := json.Marshal(SafeOnboardingValue(value))
	if strings.Contains(string(raw), "private") || !strings.Contains(string(raw), "public") || !strings.Contains(string(raw), "alloy") {
		t.Fatalf("safe output=%s", raw)
	}
}

func TestOnboardingImageQuestionsEnableVisionWithoutCamera(t *testing.T) {
	c := readyOnboarding()
	c.Onboarding.Features.ImageQA = true
	c.Onboarding.Features.Vision = false
	r, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	vision := r["Config"].(map[string]any)["LLMConfig"].(map[string]any)["VisionConfig"].(map[string]any)
	if vision["Enable"] != true || vision["SnapshotConfig"] != nil || c.Onboarding.Features.Vision {
		t.Fatalf("image-only capability=%#v", vision)
	}
	c.Onboarding.Features.ImageQA = false
	c.Onboarding.Features.Vision = true
	c.Onboarding.Features.VisionSource = "screen"
	r, err = c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	vision = r["Config"].(map[string]any)["LLMConfig"].(map[string]any)["VisionConfig"].(map[string]any)
	if vision["SnapshotConfig"].(map[string]any)["StreamType"] != float64(1) {
		t.Fatalf("screen source=%#v", vision)
	}
}

func TestOnboardingCustomToolCallingSupportsSearch(t *testing.T) {
	c := readyOnboarding()
	o := c.Onboarding
	o.LLM = OnboardingModule{Provider: "custom", Model: "third-party-model", URL: "https://example.com/chat/completions", ToolCalls: true, Credentials: map[string]string{"APIKey": "${CUSTOM_MODEL_KEY}"}}
	o.Features.MCP = []OnboardingMCP{{Name: "knowledge", URL: "https://example.com/sse", Tools: []string{"lookup"}}}
	o.Features.WebSearch = OnboardingWebSearch{Enabled: true, AgentID: "search-agent", Credentials: map[string]string{"APIKey": "${SEARCH_KEY}"}}
	r, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	voice := r["Config"].(map[string]any)
	if voice["LLMConfig"].(map[string]any)["Mode"] != "CustomLLM" || voice["WebSearchAgentConfig"].(map[string]any)["Enable"] != true {
		t.Fatalf("custom tools=%#v", voice)
	}
	o.LLM.ToolCalls = false
	if _, err := c.OnboardingRequest(); err == nil {
		t.Fatal("search accepted without explicit tool capability")
	}
}

func TestOnboardingRequestPreservesAdvancedVision(t *testing.T) {
	c := readyOnboarding()
	o := c.Onboarding
	o.Advanced.LLM = map[string]any{"VisionConfig": map[string]any{"Enable": false, "SnapshotConfig": map[string]any{"Height": 720}}}
	o.Features.ImageQA = true
	before, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.OnboardingRequest(); err != nil {
		t.Fatal(err)
	}
	after, err := json.Marshal(o)
	if err != nil || string(before) != string(after) {
		t.Fatal("building a request changed the saved onboarding configuration")
	}
	o.Features.Vision = true
	o.Features.VisionSource = "screen"
	request, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	vision := request["Config"].(map[string]any)["LLMConfig"].(map[string]any)["VisionConfig"].(map[string]any)
	snapshot := vision["SnapshotConfig"].(map[string]any)
	if snapshot["Height"] != float64(720) || snapshot["StreamType"] != float64(1) {
		t.Fatalf("saved snapshot settings were lost: %#v", snapshot)
	}
}

func TestGoogleASRCanUseProviderDefaults(t *testing.T) {
	for _, provider := range []string{"google-v1", "google-v2"} {
		c := readyOnboarding()
		c.Onboarding.ASR = OnboardingModule{Provider: provider, Language: "en-US", RecognizerPath: "projects/p/locations/l/recognizers/r", Credentials: map[string]string{"CredentialsJSON": "${GOOGLE_CREDENTIALS}"}}
		if provider == "google-v2" {
			c.Onboarding.ASR.Language = ""
		}
		request, err := c.OnboardingSpeechRequest("asr")
		if err != nil {
			t.Fatal(err)
		}
		params := request["ProviderParams"].(map[string]any)
		if params["Model"] != nil || provider == "google-v2" && params["LanguageCodes"] != nil {
			t.Fatal("empty overrides replaced provider or Recognizer defaults")
		}
	}
}

func TestAmazonASRLanguageIsOptional(t *testing.T) {
	c := readyOnboarding()
	m := OnboardingModule{Provider: "amazon", Region: "eu-west-1", Voice: "voice", Credentials: map[string]string{"ID": "${AWS_ID}", "Secret": "${AWS_SECRET}"}}
	c.Onboarding.ASR = m
	request, err := c.OnboardingSpeechRequest("asr")
	if err != nil || request["ProviderParams"].(map[string]any)["Language"] != nil {
		t.Fatalf("ASR language: %#v, %v", request, err)
	}
	c.Onboarding.TTS = m
	_, err = c.OnboardingSpeechRequest("tts")
	typed, ok := errs.As(err)
	if !ok || typed.Code != "byteplus-rtc.config.missing_field" || typed.Param != "onboarding.tts.language" {
		t.Fatalf("TTS language: %v", err)
	}
}

func TestOnboardingRejectsNonFiniteNumbers(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		set         func(*Onboarding, float64)
	}{
		{"LLM temperature", "advanced.llm.Temperature", func(o *Onboarding, n float64) { o.Advanced.LLM = map[string]any{"Temperature": n} }},
		{"LLM top-p", "advanced.llm.TopP", func(o *Onboarding, n float64) { o.Advanced.LLM = map[string]any{"TopP": n} }},
		{"ASR volume gain", "advanced", func(o *Onboarding, n float64) { o.Advanced.ASR = map[string]any{"VolumeGain": n} }},
		{"TTS pitch", "advanced.tts.ProviderParams.audio.pitch_rate", func(o *Onboarding, n float64) {
			o.Advanced.TTS = map[string]any{"ProviderParams": map[string]any{"audio": map[string]any{"pitch_rate": n}}}
		}},
		{"Realtime temperature", "realtime.temperature", func(o *Onboarding, n float64) {
			o.Mode = "realtime"
			o.Realtime = OnboardingModule{Provider: "openai", Voice: "alloy", Temperature: &n, Credentials: map[string]string{"APIKey": "${KEY}"}}
		}},
		{"Realtime threshold", "realtime.turn_detection.Threshold", func(o *Onboarding, n float64) {
			o.Mode = "realtime"
			o.Realtime = OnboardingModule{Provider: "openai", Voice: "alloy", TurnDetection: map[string]any{"Threshold": n}, Credentials: map[string]string{"APIKey": "${KEY}"}}
		}},
	} {
		for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			t.Run(tc.name+"/"+strconv.FormatFloat(n, 'g', -1, 64), func(t *testing.T) {
				defer func() {
					if value := recover(); value != nil {
						t.Fatalf("non-finite input caused a panic: %v", value)
					}
				}()
				c := readyOnboarding()
				tc.set(c.Onboarding, n)
				_, err := c.OnboardingRequest()
				typed, ok := errs.As(err)
				if !ok || typed.Code != "byteplus-rtc.config.invalid_field" || typed.Param != "onboarding."+tc.field {
					t.Fatalf("non-finite input validation: %v", err)
				}
			})
		}
	}
}
