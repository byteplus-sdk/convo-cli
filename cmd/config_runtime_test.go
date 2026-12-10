// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"convo-cli/internal/config"
)

func voiceRuntimeFixture(t *testing.T) *config.Config {
	t.Helper()
	cfg := config.Default("voice", "voice-agent", "web")
	cfg.RTC.AppID = "rtc-app"
	cfg.Onboarding = config.NewOnboarding(cfg)
	cfg.Onboarding.ASR = config.OnboardingModule{Provider: "amazon", Region: "eu-west-1", Credentials: map[string]string{"ID": "${RUNTIME_AWS_ID}", "Secret": "${RUNTIME_AWS_SECRET}"}}
	cfg.Onboarding.LLM = config.OnboardingModule{Provider: "openai", Model: "model", Credentials: map[string]string{"APIKey": "${RUNTIME_OPENAI_KEY}"}}
	cfg.Onboarding.TTS = config.OnboardingModule{Provider: "openai", Model: "tts-1", Voice: "alloy", Credentials: map[string]string{"APIKey": "${RUNTIME_OPENAI_KEY}"}}
	return cfg
}

func TestRuntimeConfigurationHandlesLegacyPartialAndReadyProjects(t *testing.T) {
	for _, state := range []string{"legacy", "partial", "ready"} {
		t.Run(state, func(t *testing.T) {
			cfg := voiceRuntimeFixture(t)
			if state == "legacy" {
				cfg.Onboarding = nil
			} else if state == "partial" {
				cfg.Onboarding.ASR = config.OnboardingModule{Provider: "amazon"}
			} else {
				t.Setenv("RUNTIME_AWS_ID", "local-id")
				t.Setenv("RUNTIME_AWS_SECRET", "local-secret")
				t.Setenv("RUNTIME_OPENAI_KEY", "local-model-key")
			}
			result := makeRuntimeConfiguration(cfg, t.TempDir())
			if result.Configured != (state != "legacy") || result.Ready != (state == "ready") || (result.Request != nil) != (state == "ready") {
				t.Fatalf("%s: %#v", state, result)
			}
			if state == "partial" && !strings.Contains(result.Readiness["field"], "asr") {
				t.Fatal("partial configuration omitted the affected field")
			}
			raw, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"local-secret", "local-model-key", "${", `"next_step"`, `"completed"`, `"step"`} {
				if strings.Contains(string(raw), forbidden) {
					t.Fatalf("runtime data contains %s", forbidden)
				}
			}
		})
	}
}

func TestRuntimeConfigurationReadsLocalCredentialsAndResolvesIdentity(t *testing.T) {
	cfg := voiceRuntimeFixture(t)
	cfg.RTC.AppID = "${RUNTIME_RTC_APP}"
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/.env.local", []byte("RUNTIME_RTC_APP=selected-rtc\nRUNTIME_AWS_ID=file-id\nRUNTIME_AWS_SECRET=file-secret\nRUNTIME_OPENAI_KEY=file-model-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := makeRuntimeConfiguration(cfg, dir)
	if !result.Ready || result.Request["AppId"] != "selected-rtc" || result.Summary["rtc"] != "selected-rtc" || cfg.RTC.AppID != "${RUNTIME_RTC_APP}" {
		t.Fatalf("local configuration: %#v", result)
	}
	if result.Summary["credentials"].(map[string]map[string]bool)["llm"]["APIKey"] != true {
		t.Fatal("local credential availability was not reported")
	}
}

func TestRuntimeConfigurationRespectsEmptyExportAndGoogleJSON(t *testing.T) {
	for _, state := range []string{"empty export", "whitespace export", "whitespace file", "invalid Google JSON"} {
		t.Run(state, func(t *testing.T) {
			cfg := voiceRuntimeFixture(t)
			for _, name := range []string{"RUNTIME_AWS_ID", "RUNTIME_AWS_SECRET", "RUNTIME_OPENAI_KEY"} {
				t.Setenv(name, "fixture-key")
			}
			dir := t.TempDir()
			if state != "invalid Google JSON" {
				value, file := "", "RUNTIME_OPENAI_KEY=file-key\n"
				if state == "whitespace export" {
					value = " \t\n "
				}
				t.Setenv("RUNTIME_OPENAI_KEY", value)
				if state == "whitespace file" {
					if err := os.Unsetenv("RUNTIME_OPENAI_KEY"); err != nil {
						t.Fatal(err)
					}
					file = "RUNTIME_OPENAI_KEY=' \t '\n"
				}
				if err := os.WriteFile(dir+"/.env.local", []byte(file), 0o600); err != nil {
					t.Fatal(err)
				}
			} else {
				cfg.Onboarding.ASR = config.OnboardingModule{Provider: "google-v1", Language: "en-US", Credentials: map[string]string{"CredentialsJSON": "${RUNTIME_GOOGLE_JSON}"}}
				t.Setenv("RUNTIME_GOOGLE_JSON", "[]")
			}
			result := makeRuntimeConfiguration(cfg, dir)
			if result.Ready || result.CredentialReady || result.Request != nil {
				t.Fatalf("invalid credential readiness: %#v", result)
			}
			if state != "invalid Google JSON" && !reflect.DeepEqual(result.MissingEnv, []string{"RUNTIME_OPENAI_KEY"}) {
				t.Fatal("an empty exported value used the local file fallback")
			}
			if state == "invalid Google JSON" && result.Readiness["field"] != "onboarding.asr.credentials.CredentialsJSON" {
				t.Fatal("invalid credentials omitted their configuration field")
			}
		})
	}
}

func TestRuntimeConfigurationIgnoresInactiveRealtimeProviders(t *testing.T) {
	cfg := voiceRuntimeFixture(t)
	cfg.Onboarding.Mode = "realtime"
	cfg.Onboarding.Realtime = config.OnboardingModule{Provider: "openai", Voice: "alloy", Credentials: map[string]string{"APIKey": "${RUNTIME_REALTIME_KEY}"}}
	t.Setenv("RUNTIME_REALTIME_KEY", "realtime-key")
	result := makeRuntimeConfiguration(cfg, t.TempDir())
	if !result.Ready || result.Request["LLMConfig"] == nil || len(result.MissingEnv) != 0 || result.Summary["asr"] != nil || result.Summary["realtime"] == nil {
		t.Fatalf("Realtime configuration: %#v", result)
	}
}

func TestRuntimeConfigurationReportsInvalidSavedNumbers(t *testing.T) {
	cfg := voiceRuntimeFixture(t)
	cfg.Onboarding.TTS = config.OnboardingModule{Provider: "seed", Version: "2.0", Voice: "voice", AuthMode: "api-key", Credentials: map[string]string{"ApiKey": "${RUNTIME_OPENAI_KEY}"}}
	cfg.Onboarding.Advanced.ASR = map[string]any{"VolumeGain": math.NaN()}
	result := makeRuntimeConfiguration(cfg, t.TempDir())
	if result.Ready || result.Request != nil || result.Readiness["code"] != "byteplus-rtc.config.invalid_field" {
		t.Fatalf("invalid saved configuration: %#v", result)
	}
	if _, err := json.Marshal(result); err != nil {
		t.Fatalf("runtime result is not serializable: %v", err)
	}
}

func TestConfigRuntimeCommandPreservesProjectFiles(t *testing.T) {
	cfg := voiceRuntimeFixture(t)
	dir := t.TempDir()
	if err := config.Save(cfg, config.Path(dir)); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(config.Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	oldFormat := flagFormat
	t.Cleanup(func() { flagFormat = oldFormat })
	flagFormat = "json"
	cmd := newConfigCmd()
	cmd.SetArgs([]string{"show", "--runtime"})
	cmd.SetErr(io.Discard)
	text := captureCommandStdout(t, cmd.Execute)
	var data struct{ Data runtimeConfiguration }
	if err := json.Unmarshal([]byte(text), &data); err != nil || !data.Data.Configured || data.Data.Ready {
		t.Fatalf("runtime command: %s, %v", text, err)
	}
	after, err := os.ReadFile(config.Path(dir))
	if err != nil || string(before) != string(after) {
		t.Fatal("reading runtime configuration changed the project")
	}
}
