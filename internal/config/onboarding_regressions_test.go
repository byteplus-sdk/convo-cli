// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import (
	"encoding/json"
	"reflect"
	"testing"

	"convo-cli/internal/errs"
)

func TestRealtimeVoiceMatchesOfficialContract(t *testing.T) {
	for _, voice := range []string{"alloy", "ash", "ballad", "coral", "echo", "sage", "shimmer", "verse", "nova", "fable", "onyx", "unknown"} {
		t.Run(voice, func(t *testing.T) {
			c := readyOnboarding()
			c.Onboarding.Mode = "realtime"
			c.Onboarding.Realtime = OnboardingModule{Provider: "openai", Voice: "alloy", Credentials: map[string]string{"APIKey": "${KEY}"}}
			valid := voice != "nova" && voice != "fable" && voice != "onyx" && voice != "unknown"
			err := c.Set("onboarding.realtime.voice", voice)
			if (err == nil) != valid {
				t.Fatalf("structured voice validation: %v", err)
			}
			c.Onboarding.Realtime.Voice = voice
			request, err := c.OnboardingRequest()
			if !valid {
				if typed, ok := errs.As(err); !ok || typed.Param != "onboarding.realtime.voice" || request != nil {
					t.Fatalf("unsupported voice request: %v", err)
				}
				return
			}
			if err != nil || request["LLMConfig"].(map[string]any)["Voice"] != voice || request["Config"] != nil {
				t.Fatalf("Realtime request: %v", err)
			}
		})
	}
	for _, voice := range []string{"nova", "fable", "onyx"} {
		c := readyOnboarding()
		c.Onboarding.TTS = OnboardingModule{Provider: "openai", Model: "tts-1", Voice: voice, Credentials: map[string]string{"APIKey": "${KEY}"}}
		request, err := c.OnboardingRequest()
		if err != nil || request["Config"].(map[string]any)["TTSConfig"].(map[string]any)["ProviderParams"].(map[string]any)["Voice"] != voice {
			t.Fatalf("ordinary OpenAI TTS voice %s: %v", voice, err)
		}
	}
}

func TestTTSProviderParamsRejectsExplicitNull(t *testing.T) {
	c := readyOnboarding()
	before, _ := json.Marshal(c)
	if err := c.Set("onboarding.advanced.tts.ProviderParams", "null"); err == nil {
		t.Fatal("structured write accepted null provider parameters")
	}
	after, _ := json.Marshal(c)
	if string(before) != string(after) {
		t.Fatal("failed provider parameter write changed configuration")
	}
	c.Onboarding.Advanced.TTS = map[string]any{"ProviderParams": map[string]any(nil)}
	if request, err := c.OnboardingRequest(); err == nil || request != nil {
		t.Fatal("request accepted a nil provider parameter map")
	}
	for _, value := range []any{nil, []any{}, "invalid"} {
		c.Onboarding.Advanced.TTS = map[string]any{"ProviderParams": value}
		path := Path(t.TempDir())
		if err := Save(c, path); err != nil {
			t.Fatal(err)
		}
		loaded, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		request, err := loaded.OnboardingRequest()
		if typed, ok := errs.As(err); !ok || typed.Param != "onboarding.advanced.tts.ProviderParams" || request != nil {
			t.Fatalf("saved non-object provider parameters: %v", err)
		}
	}
	if err := c.Set("onboarding.advanced.tts.ProviderParams", "{}"); err != nil {
		t.Fatal(err)
	}
	request, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	params, ok := request["Config"].(map[string]any)["TTSConfig"].(map[string]any)["ProviderParams"].(map[string]any)
	if !ok || params["audio"].(map[string]any)["voice_type"] != c.Onboarding.TTS.Voice {
		t.Fatal("empty override lost generated provider parameters")
	}
}

func TestStructuredResourceUpdatesKeepExplicitMetadata(t *testing.T) {
	for _, name := range []string{"asr", "llm", "tts"} {
		for _, root := range []bool{false, true} {
			t.Run(name+"/"+map[bool]string{false: "module", true: "root"}[root], func(t *testing.T) {
				c := readyOnboarding()
				m := c.Onboarding.Module(name)
				m.AccessChecked = true
				var fields map[string]string
				switch name {
				case "asr":
					m.AuthMode, m.AppID, m.AppName = "application", "old-app", "Old app"
					m.Credentials = map[string]string{"AccessToken": "${OLD_TOKEN}"}
					fields = map[string]string{"app_id": "new-app", "app_name": "Selected app"}
				case "llm":
					m.EndpointName, m.APIKeyName = "Old endpoint", "Old key"
					m.Credentials = map[string]string{"APIKey": "${OLD_KEY}"}
					fields = map[string]string{"endpoint_id": "new-endpoint", "endpoint_name": "Selected endpoint", "api_key_id": "new-key", "api_key_name": "Selected key"}
				case "tts":
					m.VoiceName, m.VoiceSource = "Old voice", "manual"
					m.AppID, m.AppName = "old-app", "Old TTS app"
					fields = map[string]string{"app_id": "new-app", "app_name": "Selected TTS app", "voice": "en_selected_uranus_bigtts", "voice_name": "Selected voice", "voice_source": "documentation"}
				}
				others := map[string]OnboardingModule{}
				for _, other := range []string{"asr", "llm", "tts"} {
					if other != name {
						others[other] = *c.Onboarding.Module(other)
					}
				}
				path, value := "onboarding."+name, any(fields)
				if root {
					path, value = "onboarding", map[string]any{name: fields}
				}
				raw, _ := json.Marshal(value)
				if err := c.Set(path, string(raw)); err != nil {
					t.Fatal(err)
				}
				for field, want := range fields {
					if got, err := c.Get("onboarding." + name + "." + field); err != nil || got != want {
						t.Fatalf("explicit %s = %q, %v; want %q", field, got, err, want)
					}
				}
				m = c.Onboarding.Module(name)
				if m.AccessChecked || name == "asr" && m.Credentials["AccessToken"] != "" || name == "llm" && m.Credentials["APIKey"] != "" {
					t.Fatal("new resource retained inherited credentials or access state")
				}
				if name == "tts" && m.Credentials["ApiKey"] != "${TTS_KEY}" {
					t.Fatal("voice metadata update lost the current API key")
				}
				for other, previous := range others {
					if !reflect.DeepEqual(previous, *c.Onboarding.Module(other)) {
						t.Fatalf("metadata update changed %s", other)
					}
				}
			})
		}
	}
}
