// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"convo-cli/internal/errs"
)

func TestOnboardingStructuredAccessor(t *testing.T) {
	c := Default("agent", "voice-agent", "web")
	for _, field := range []struct{ path, value, want string }{
		{"onboarding.asr.provider", "seed", "seed"},
		{"onboarding.asr.version", "2.0", "2.0"},
		{"onboarding.asr.auth_mode", "api-key", "api-key"},
		{"onboarding.asr.credentials.ApiKey", "${ASR_KEY}", "${ASR_KEY}"},
		{"onboarding.llm.provider", "modelark", "modelark"},
		{"onboarding.llm.tool_calls", "true", "true"},
		{"onboarding.advanced.llm.Temperature", "0.5", "0.5"},
		{"onboarding.advanced.asr.VADConfig.AIVAD", "true", "true"},
		{"onboarding.advanced.asr.VADConfig.SilenceTime", "500", "500"},
		{"onboarding.advanced.tts.IgnoreBracketText", "[2,4]", "[2,4]"},
		{"onboarding.features.mcp", `[{"name":"knowledge","url":"https://example.com/sse","tools":["lookup"]}]`, `[{"name":"knowledge","url":"https://example.com/sse","tools":["lookup"]}]`},
		{"onboarding.features.subtitle_mode", "3", "3"},
		{"onboarding.features.subtitle_mode", "null", "null"},
		{"onboarding.realtime.temperature", "0.8", "0.8"},
		{"onboarding.realtime.temperature", "null", "null"},
	} {
		if err := c.Set(field.path, field.value); err != nil {
			t.Fatalf("Set %s: %v", field.path, err)
		}
		got, err := c.Get(field.path)
		if err != nil || got != field.want {
			t.Fatalf("Get %s = %q, %v; want %q", field.path, got, err, field.want)
		}
	}
	for _, name := range []string{"asr", "llm", "tts", "realtime"} {
		m := c.Onboarding.Module(name)
		if m.Model != "" || m.Voice != "" || m.Region != "" {
			t.Fatalf("%s received resource defaults: %+v", name, m)
		}
	}
	if c.Onboarding.ASR.Credentials["ApiKey"] != "${ASR_KEY}" || c.Features.Subtitles != c.Onboarding.Features.Subtitles {
		t.Fatal("structured edits lost credentials or feature synchronization")
	}
}

func TestOnboardingAccessorReadsUnsavedDefaults(t *testing.T) {
	c := Default("agent", "voice-agent", "web")
	got, err := c.Get("onboarding.mode")
	if err != nil || got != "voice-chat" || c.Onboarding != nil {
		t.Fatalf("default read: %q, %v", got, err)
	}
	if _, err := c.Get("onboarding.asr.credentials.ApiKey"); err == nil {
		t.Fatal("missing credential was readable")
	}
}

func TestOnboardingSetRejectsInvalidValuesAtomically(t *testing.T) {
	for _, field := range []struct{ path, value string }{
		{"onboarding.step", "asr"},
		{"onboarding.completed", "[]"},
		{"onboarding", `{"step":"asr"}`},
		{"onboarding.asr.unknown", "x"},
		{"onboarding.asr.provider", "unknown"},
		{"onboarding.asr.credentials.ApiKey", "test-key"},
		{"onboarding.asr.credentials.ApiKey", "prefix-${ASR_KEY}"},
		{"onboarding.asr.credentials.ApiKey", "${INVALID-NAME}"},
		{"onboarding.asr.credentials", `{"ApiKey":"test-key"}`},
		{"onboarding.role", "${ASR_KEY}"},
		{"onboarding.llm.tool_calls", "1"},
		{"onboarding.features.subtitle_mode", "1.5"},
		{"onboarding.features.subtitle_mode", "2"},
		{"onboarding.features.mcp", "["},
		{"onboarding.features.mcp", "[] []"},
		{"onboarding.features", `{"unknown":true}`},
		{"onboarding.realtime.turn_detection", `{"Threshold":2}`},
		{"onboarding.advanced.llm.Temperature", "NaN"},
		{"onboarding.advanced.llm.Temperature", "0.5 0.6"},
	} {
		t.Run(field.path+"/"+field.value, func(t *testing.T) {
			c := readyOnboarding()
			before, _ := json.Marshal(c)
			if err := c.Set(field.path, field.value); err == nil {
				t.Fatalf("accepted %s", field.path)
			}
			after, _ := json.Marshal(c)
			if string(before) != string(after) {
				t.Fatal("failed write changed configuration")
			}
		})
	}
	c := Default("agent", "voice-agent", "web")
	if err := c.Set("onboarding.asr.provider", "invalid"); err == nil || c.Onboarding != nil {
		t.Fatal("failed write persisted initial configuration")
	}
}

func TestOnboardingProviderChangesPreserveOtherModules(t *testing.T) {
	for _, path := range []string{"onboarding.tts.provider", "onboarding.tts", "onboarding"} {
		t.Run(path, func(t *testing.T) {
			c := readyOnboarding()
			before, _ := json.Marshal(c.Onboarding)
			c.Onboarding.Advanced.TTS = map[string]any{"ProviderParams": map[string]any{"audio": map[string]any{"speech_rate": 10}}, "Context": map[string]any{"TagParse": true}, "AutoActive": true}
			value := "minimax"
			if path == "onboarding.tts" {
				value = `{"provider":"minimax"}`
			} else if path == "onboarding" {
				value = `{"tts":{"provider":"minimax"}}`
			}
			if err := c.Set(path, value); err != nil {
				t.Fatal(err)
			}
			want := OnboardingModule{Provider: "minimax", VoiceSource: "manual"}
			if !reflect.DeepEqual(c.Onboarding.TTS, want) {
				t.Fatalf("TTS retained previous provider settings: %+v", c.Onboarding.TTS)
			}
			if !reflect.DeepEqual(c.Onboarding.Advanced.TTS, map[string]any{"AutoActive": true}) {
				t.Fatalf("advanced settings: %+v", c.Onboarding.Advanced.TTS)
			}
			var previous Onboarding
			if err := json.Unmarshal(before, &previous); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(previous.ASR, c.Onboarding.ASR) || !reflect.DeepEqual(previous.LLM, c.Onboarding.LLM) || previous.Role != c.Onboarding.Role || previous.Welcome != c.Onboarding.Welcome {
				t.Fatal("provider change affected another module or persona")
			}
		})
	}
}

func TestSeedApplicationResourceChangesInvalidateCredentials(t *testing.T) {
	for _, name := range []string{"asr", "tts"} {
		for _, field := range []struct{ key, value string }{{"app_id", "new-app"}, {"resource_project", "new-project"}, {"auth_mode", "api-key"}} {
			for _, structured := range []bool{false, true} {
				t.Run(name+"/"+field.key+"/"+map[bool]string{false: "field", true: "object"}[structured], func(t *testing.T) {
					c := readyOnboarding()
					m := c.Onboarding.Module(name)
					m.AuthMode, m.AppID, m.AppName, m.ResourceProject = "application", "old-app", "Old app", "old-project"
					m.AccessChecked = true
					m.Credentials = map[string]string{"AccessToken": "${OLD_TOKEN}", "token": "${OLD_TOKEN}"}
					path, value := "onboarding."+name+"."+field.key, field.value
					if structured {
						path = "onboarding." + name
						raw, _ := json.Marshal(map[string]string{field.key: field.value})
						value = string(raw)
					}
					if err := c.Set(path, value); err != nil {
						t.Fatal(err)
					}
					m = c.Onboarding.Module(name)
					if m.Credentials["token"] != "" || m.Credentials["AccessToken"] != "" || m.AppName != "" || m.AccessChecked {
						t.Fatalf("stale application credentials: %+v", m)
					}
				})
			}
		}
	}
}

func TestModelArkResourceChangesInvalidateCredentials(t *testing.T) {
	for _, field := range []struct{ key, value string }{{"api_key_id", "new-key"}, {"resource_project", "new-project"}, {"endpoint_id", "new-endpoint"}} {
		for _, root := range []bool{false, true} {
			t.Run(field.key+"/"+map[bool]string{false: "field", true: "root"}[root], func(t *testing.T) {
				c := readyOnboarding()
				m := &c.Onboarding.LLM
				m.ResourceProject, m.APIKeyName, m.EndpointName, m.AccessChecked = "old-project", "Old key", "Old endpoint", true
				m.Credentials = map[string]string{"APIKey": "${OLD_KEY}"}
				path, value := "onboarding.llm."+field.key, field.value
				if root {
					path = "onboarding"
					raw, _ := json.Marshal(map[string]any{"llm": map[string]string{field.key: field.value}})
					value = string(raw)
				}
				if err := c.Set(path, value); err != nil {
					t.Fatal(err)
				}
				m = &c.Onboarding.LLM
				if m.AccessChecked {
					t.Fatal("resource change retained access check")
				}
				if field.key == "endpoint_id" {
					if m.Credentials["APIKey"] != "${OLD_KEY}" || m.APIKeyName != "Old key" || m.EndpointName != "" {
						t.Fatalf("endpoint change: %+v", m)
					}
				} else if m.Credentials["APIKey"] != "" || m.APIKeyName != "" || field.key == "resource_project" && m.EndpointName != "" {
					t.Fatalf("stale key resource: %+v", m)
				}
			})
		}
	}
}

func TestSeedAPIKeySurvivesVoiceAndLanguageChanges(t *testing.T) {
	c := readyOnboarding()
	for _, field := range []struct{ path, value string }{
		{"onboarding.asr.language", "zh-CN"},
		{"onboarding.tts.voice", "en_male_test_uranus_bigtts"},
		{"onboarding.tts", `{"language":"en-US"}`},
	} {
		if err := c.Set(field.path, field.value); err != nil {
			t.Fatal(err)
		}
	}
	if c.Onboarding.ASR.Credentials["ApiKey"] != "${ASR_KEY}" || c.Onboarding.TTS.Credentials["ApiKey"] != "${TTS_KEY}" || c.Onboarding.LLM.Provider != "modelark" {
		t.Fatal("voice/language change lost provider credentials")
	}
}

func TestSeedAuthModeChangeDropsPreviousAPIKey(t *testing.T) {
	c := readyOnboarding()
	if err := c.Set("onboarding.asr.auth_mode", "application"); err != nil {
		t.Fatal(err)
	}
	if c.Onboarding.ASR.Credentials["ApiKey"] != "" {
		t.Fatal("application authentication retained API-key credentials")
	}
}

func TestRTCApplicationNameAccessor(t *testing.T) {
	c := readyOnboarding()
	if err := c.Set("rtc.app_name", "Support"); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Get("rtc.app_name"); err != nil || got != "Support" {
		t.Fatalf("application name: %q, %v", got, err)
	}
	if err := c.Set("rtc.app_id", c.RTC.AppID); err != nil || c.RTC.AppName != "Support" {
		t.Fatal("unchanged application lost its name")
	}
	if err := c.Set("rtc.app_id", "new-app"); err != nil || c.RTC.AppName != "" {
		t.Fatal("new application retained its previous name")
	}
}

func TestLegacyOnboardingYAMLIgnoresLifecycleFields(t *testing.T) {
	c := readyOnboarding()
	raw, err := Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	raw = []byte(strings.Replace(string(raw), "onboarding:\n", "onboarding:\n    step: tts\n    completed: [asr, llm]\n", 1))
	path := Path(t.TempDir())
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || loaded.Onboarding == nil || loaded.Onboarding.ASR.Provider != "seed" {
		t.Fatalf("legacy load: %v", err)
	}
	if err := Save(loaded, path); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	public, _ := json.Marshal(SafeOnboardingValue(loaded.Onboarding))
	for _, value := range []string{string(saved), string(public), strings.Join(SettableFields(), ",")} {
		if strings.Contains(value, "step") || strings.Contains(value, "completed") {
			t.Fatal("configuration output retained lifecycle fields")
		}
	}
	if strings.Contains(string(public), "credentials") || strings.Contains(string(public), "${") {
		t.Fatal("safe configuration retained credentials")
	}
}

func TestOnboardingAccessorCanRecoverNonFiniteAdvancedValue(t *testing.T) {
	c := readyOnboarding()
	c.Onboarding.Advanced.ASR = map[string]any{"VolumeGain": math.NaN()}
	if err := c.Set("onboarding.unknown", "x"); err == nil {
		t.Fatal("unknown field accepted")
	}
	if err := c.Set("onboarding.advanced.asr.VolumeGain", "1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.OnboardingRequest(); err != nil {
		t.Fatal(err)
	}
	if err := c.Set("onboarding.advanced.asr", "{}"); err != nil || len(c.Onboarding.Advanced.ASR) != 0 {
		t.Fatalf("clear advanced object: %v", err)
	}
}

func TestOnboardingPartialCallbackConfiguration(t *testing.T) {
	c := readyOnboarding()
	if err := c.Set("onboarding.advanced.agent.ServerMessageURLForRTS", "https://example.com/events"); err != nil {
		t.Fatal(err)
	}
	err := c.Onboarding.ValidateSection("advanced")
	if typed, ok := errs.As(err); !ok || typed.Param != "onboarding.advanced.credentials.ServerMessageSignatureForRTS" {
		t.Fatalf("callback signature: %v", err)
	}
	if err := c.Set("onboarding.advanced.credentials.ServerMessageSignatureForRTS", "${CALLBACK_SIGNATURE}"); err != nil {
		t.Fatal(err)
	}
	if err := c.Onboarding.ValidateSection("advanced"); err != nil {
		t.Fatal(err)
	}
}
