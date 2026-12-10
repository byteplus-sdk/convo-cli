// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	"convo-cli/internal/config"
	projectenv "convo-cli/internal/env"
	"convo-cli/internal/errs"
	"convo-cli/internal/openapi"
)

func runVoiceResources(t *testing.T, args ...string) map[string]any {
	t.Helper()
	oldFormat, oldDryRun := flagFormat, flagDryRun
	t.Cleanup(func() { flagFormat, flagDryRun = oldFormat, oldDryRun })
	flagFormat, flagDryRun = "json", false
	cmd := newAgentCmd()
	cmd.SetArgs(append([]string{"resources"}, args...))
	cmd.SetErr(io.Discard)
	text := captureCommandStdout(t, cmd.Execute)
	var envelope struct{ Data map[string]any }
	if err := json.Unmarshal([]byte(text), &envelope); err != nil {
		t.Fatalf("resource data: %s, %v", text, err)
	}
	return envelope.Data
}

func TestVoiceModuleResourcesQuerySelectedProvider(t *testing.T) {
	for _, module := range []string{"asr", "llm", "tts"} {
		t.Run(module, func(t *testing.T) {
			resourceFixture(t, "", false)
			transport := authHTTPClient.Transport
			actions := []string{}
			authHTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				actions = append(actions, r.URL.Query().Get("Action"))
				return transport.RoundTrip(r)
			})}
			cfg := voiceRuntimeFixture(t)
			cfg.Onboarding.ASR = config.OnboardingModule{Provider: "seed", AuthMode: "application", ResourceProject: "default"}
			cfg.Onboarding.TTS = cfg.Onboarding.ASR
			cfg.Onboarding.LLM = config.OnboardingModule{Provider: "modelark", ResourceProject: "default"}
			dir := t.TempDir()
			if err := config.Save(cfg, config.Path(dir)); err != nil {
				t.Fatal(err)
			}
			t.Chdir(dir)
			before, _ := os.ReadFile(config.Path(dir))
			data := runVoiceResources(t, "--module", module)
			want := []string{"ListApplications"}
			kind := "speech_apps"
			if module == "llm" {
				want, kind = []string{"ListEndpoints", "ListApiKeys"}, "model_endpoints"
			}
			if !reflect.DeepEqual(actions, want) || len(data["resources"].(map[string]any)[kind].([]any)) != 1 {
				t.Fatalf("module resources: %v, %#v", actions, data)
			}
			after, _ := os.ReadFile(config.Path(dir))
			if string(before) != string(after) {
				t.Fatal("resource discovery changed configuration")
			}
		})
	}
}

func TestVoiceModuleAssociationSavesScopedCredentials(t *testing.T) {
	resourceFixture(t, "", false)
	previous := speechPreflightHTTP
	t.Cleanup(func() { speechPreflightHTTP = previous })
	speechPreflightHTTP = &http.Client{Transport: speechCheckTransport(func(r *http.Request) (*http.Response, error) {
		digest := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		return &http.Response{StatusCode: 101, Header: http.Header{"Upgrade": {"websocket"}, "Sec-Websocket-Accept": {base64.StdEncoding.EncodeToString(digest[:])}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	cfg := voiceRuntimeFixture(t)
	cfg.Onboarding.ASR = config.OnboardingModule{Provider: "seed", Version: "2.0", AuthMode: "application", AppID: "speech-1", ResourceProject: "default", Language: "en-US"}
	dir := t.TempDir()
	if err := config.Save(cfg, config.Path(dir)); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	data := runVoiceResources(t, "--module", "asr", "--write")
	if data["configured"] != true {
		t.Fatal("association did not return the saved configuration")
	}
	loaded, err := config.Load(config.Path(dir))
	if err != nil || loaded.Onboarding.ASR.Credentials["AccessToken"] != "${ASR_BYTEPLUS_SEED_SPEECH_ACCESS_TOKEN}" || !loaded.Onboarding.ASR.AccessChecked || loaded.Onboarding.LLM.Provider != "openai" || loaded.Onboarding.ASR.AppName != "Support speech" {
		t.Fatalf("association: %#v, %v", loaded, err)
	}
	raw, _ := os.ReadFile(dir + "/.env.local")
	if !strings.Contains(string(raw), "ASR_BYTEPLUS_SEED_SPEECH_ACCESS_TOKEN=") {
		t.Fatal("the scoped credential was not saved locally")
	}
	encoded, _ := json.Marshal(data)
	if strings.Contains(string(encoded), "selected-speech-secret") {
		t.Fatal("resource association exposed a credential")
	}
}

func TestVoiceResourceDiscoveryReportsCurrentVoiceSource(t *testing.T) {
	previous := fetchSystemVoices
	t.Cleanup(func() { fetchSystemVoices = previous })
	fetchSystemVoices = func(context.Context, string) ([]config.SeedVoice, error) {
		return []config.SeedVoice{{ID: "voice-current", Name: "Current voice", Version: "2.0"}}, nil
	}
	cfg := voiceRuntimeFixture(t)
	cfg.Onboarding.TTS = config.OnboardingModule{Provider: "seed", Version: "2.0", VoiceCategory: "system"}
	dir := t.TempDir()
	if err := config.Save(cfg, config.Path(dir)); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	data := runVoiceResources(t, "--module", "tts", "--voices")
	voices := data["resources"].(map[string]any)["voices"].([]any)
	source := data["resource_sources"].(map[string]any)["voices"].(map[string]any)
	if len(voices) != 1 || voices[0].(map[string]any)["display_name"] != "Current voice" || source["url"] != seedSystemVoiceSource("2.0") || source["queried_at"] == "" {
		t.Fatalf("current voice source: %#v", data)
	}
}

func TestVoiceResourceDryRunAndInvalidOptions(t *testing.T) {
	cfg := voiceRuntimeFixture(t)
	dir := t.TempDir()
	if err := config.Save(cfg, config.Path(dir)); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	oldFormat, oldDryRun := flagFormat, flagDryRun
	t.Cleanup(func() { flagFormat, flagDryRun = oldFormat, oldDryRun })
	flagFormat, flagDryRun = "json", true
	cmd := newAgentCmd()
	cmd.SetArgs([]string{"resources", "--module", "asr", "--write"})
	cmd.SetErr(io.Discard)
	text := captureCommandStdout(t, cmd.Execute)
	if !strings.Contains(text, `"written": false`) {
		t.Fatal("dry-run did not report its write preview")
	}
	if _, err := os.Stat(dir + "/.env.local"); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote credentials")
	}
	for _, args := range [][]string{{"--module", "unknown"}, {"--module", "rtc", "--voices"}, {"--voices", "--write"}} {
		cmd := newAgentCmd()
		cmd.SetArgs(append([]string{"resources"}, args...))
		cmd.SetErr(io.Discard)
		err := cmd.Execute()
		if typed, ok := errs.As(err); !ok || typed.Code != "byteplus-rtc.cli.invalid_flag" {
			t.Fatalf("invalid resource options: %v", err)
		}
	}
}

func TestRootHasNoSetupCommand(t *testing.T) {
	for _, cmd := range NewRootCmd().Commands() {
		if cmd.Name() == "setup" {
			t.Fatal("the CLI registers an onboarding wizard")
		}
	}
}

func TestVoiceRTCWriteOverridesApplicationAndClearsPreviousKey(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		t.Run(map[bool]string{false: "key lookup", true: "GetToken fallback"}[fallback], func(t *testing.T) {
			cfg := voiceRuntimeFixture(t)
			cfg.UseBrowserAgent()
			cfg.RTC.AppID, cfg.RTC.AppName = "rtc-old", "Old RTC"
			fake := &fakeRTCAppClient{appKey: "new-key"}
			if fallback {
				fake.appKeyErr = &openapi.APIError{Action: "DescribeAppKeys", HTTPStatus: http.StatusForbidden, Code: "AccessDenied"}
			}
			previous := newDevConsoleClient
			newDevConsoleClient = func(*config.Config) (devConsoleClient, error) { return fake, nil }
			t.Cleanup(func() { newDevConsoleClient = previous })
			t.Setenv("RTC_APP_ID", "rtc-old")
			t.Setenv("RTC_APP_KEY", "old-key")
			dir := t.TempDir()
			local := map[string]string{"RTC_APP_ID": "rtc-old", "RTC_APP_KEY": "old-key"}
			if _, err := projectenv.Write(projectenv.Path(dir), local); err != nil {
				t.Fatal(err)
			}
			cmd := (bytePlusAgentResourceContract{}).Command()
			cmd.SetContext(context.Background())
			cmd.SetErr(io.Discard)
			if err := cmd.Flags().Set("app-id", "rtc-new"); err != nil {
				t.Fatal(err)
			}
			if err := associateVoiceRTC(cmd, cfg, local, dir); err != nil {
				t.Fatal(err)
			}
			saved, err := projectenv.Load(projectenv.Path(dir))
			key := "new-key"
			if fallback {
				key = ""
			}
			if err != nil || saved["RTC_APP_ID"] != "rtc-new" || saved["RTC_APP_KEY"] != key || fake.requestedID != "rtc-new" || cfg.RTC.AppName != "" {
				t.Fatalf("RTC association: id=%s key_matched=%v lookup=%s error=%v", saved["RTC_APP_ID"], saved["RTC_APP_KEY"] == key, fake.requestedID, err)
			}
		})
	}
}

func TestFailedVoiceProbeClearsPreviousAccessCheck(t *testing.T) {
	resourceFixture(t, "", false)
	previous := speechPreflightHTTP
	t.Cleanup(func() { speechPreflightHTTP = previous })
	speechPreflightHTTP = &http.Client{Transport: speechCheckTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	cfg := voiceRuntimeFixture(t)
	cfg.Onboarding.ASR = config.OnboardingModule{Provider: "seed", Version: "2.0", Language: "en-US", AuthMode: "application", AppID: "speech-other", ResourceProject: "default", AccessChecked: true}
	dir := t.TempDir()
	if err := config.Save(cfg, config.Path(dir)); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	oldDryRun := flagDryRun
	t.Cleanup(func() { flagDryRun = oldDryRun })
	flagDryRun = false
	cmd := (bytePlusAgentResourceContract{}).Command()
	cmd.SetContext(context.Background())
	cmd.SetErr(io.Discard)
	if err := cmd.Flags().Set("resource-project", "other"); err != nil {
		t.Fatal(err)
	}
	if typed, ok := errs.As(runModuleResources(cmd, "asr", "other", false, true)); !ok || typed.Code != "byteplus-rtc.openapi.request_failed" {
		t.Fatalf("expected a failed speech probe: %v", typed)
	}
	loaded, err := config.Load(config.Path(dir))
	if err != nil || loaded.Onboarding.ASR.AccessChecked || loaded.Onboarding.ASR.ResourceProject != "other" {
		t.Fatalf("failed probe preserved a successful access check: %v", err)
	}
	if makeRuntimeConfiguration(loaded, dir).CloudChecks["asr"] != "not-checked" {
		t.Fatal("runtime data reported a stale successful check")
	}
}

func TestVoiceResourceFailureRetainsProjectOverride(t *testing.T) {
	resourceFixture(t, "ListApplications", false)
	cfg := voiceRuntimeFixture(t)
	cfg.Onboarding.ASR = config.OnboardingModule{Provider: "seed", Version: "2.0", Language: "en-US", AuthMode: "application", ResourceProject: "old"}
	dir := t.TempDir()
	if err := config.Save(cfg, config.Path(dir)); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	cmd := (bytePlusAgentResourceContract{}).Command()
	cmd.SetContext(context.Background())
	cmd.SetErr(io.Discard)
	if err := cmd.Flags().Set("resource-project", "new"); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(config.Path(dir))
	err := runModuleResources(cmd, "asr", "new", false, false)
	typed, ok := errs.As(err)
	if !ok || !strings.Contains(strings.Join(typed.Details["retry_argv"].([]string), " "), "--resource-project new") {
		t.Fatalf("resource retry lost its project: %v", err)
	}
	after, _ := os.ReadFile(config.Path(dir))
	if string(before) != string(after) {
		t.Fatal("failed resource discovery changed the saved project")
	}
}
