// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"convo-cli/internal/config"
	"convo-cli/internal/errs"
)

func TestSeedSystemVoiceDirectoryReadsCurrentContents(t *testing.T) {
	previous := seedVoiceCatalogHTTP
	t.Cleanup(func() { seedVoiceCatalogHTTP = previous })
	requests := 0
	seedVoiceCatalogHTTP = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests++
		if request.URL.Host != "www.byteplus.com" || request.URL.Query().Get("DocumentCode") != "tts-voice-list" || request.Header.Get("Authorization") != "" {
			t.Fatal("voice discovery used an unexpected source or credential")
		}
		name, id := "First voice", "first_voice"
		if requests == 2 {
			name, id = "New voice", "newvoice"
		}
		content := "| Sample | Name | Speaker ID |\n|---|---|---|\n| | <strong>" + name + "</strong> | <code>" + id + "</code> |\n"
		raw, _ := json.Marshal(map[string]any{"Result": map[string]string{"Content": content}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(raw))), Header: http.Header{}}, nil
	})}
	for _, expected := range []string{"first_voice", "newvoice"} {
		voices, err := fetchSeedSystemVoices(context.Background(), "2.0")
		if err != nil || len(voices) != 1 || voices[0].ID != expected || voices[0].Version != "2.0" {
			t.Fatalf("current directory: %#v, %v", voices, err)
		}
	}
	if requests != 2 {
		t.Fatal("voice discovery reused stale directory contents")
	}
}

func TestSeedSystemVoiceDirectoryFallbackAndFailures(t *testing.T) {
	previous := seedVoiceCatalogHTTP
	t.Cleanup(func() { seedVoiceCatalogHTTP = previous })
	for _, tc := range []struct {
		name, body string
		status     int
		wantError  bool
	}{
		{"markdown fallback", `{"Result":{"Content":"{}","MDContent":"| Voice | Speaker ID |\n|---|---|\n| Anna | anna_voice |\n| Anna | anna_voice |"}}`, 200, false},
		{"HTTP failure", "", 503, true},
		{"invalid JSON", "not-json", 200, true},
		{"empty directory", `{"Result":{"Content":"No voice table"}}`, 200, true},
		{"oversized response", strings.Repeat("x", (2<<20)+1), 200, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seedVoiceCatalogHTTP = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: http.Header{}}, nil
			})}
			voices, err := fetchSeedSystemVoices(context.Background(), "1.0")
			if tc.wantError {
				if typed, ok := errs.As(err); !ok || typed.Code != "byteplus-rtc.docs.request_failed" {
					t.Fatalf("directory failure: %v", err)
				}
			} else if err != nil || len(voices) != 1 || voices[0].ID != "anna_voice" {
				t.Fatalf("directory fallback: %#v, %v", voices, err)
			}
		})
	}
}

func TestSeedVoiceDirectoryDecodesMarkdownIdentifiers(t *testing.T) {
	content := "| Name | Speaker ID |\n|---|---|\n| Fernando\\-Martinez | en_male_fernando\\-martinez_uranus_bigtts |\n| Guide | voice\\_identifier |"
	voices := parseSeedVoiceDirectory(content, "2.0")
	if len(voices) != 2 || voices[0].ID != "en_male_fernando-martinez_uranus_bigtts" || voices[0].Name != "Fernando-Martinez" || voices[1].ID != "voice_identifier" {
		t.Fatalf("Markdown identifiers: %#v", voices)
	}
}

func TestSeedVoiceDirectoryFailureKeepsManualSelection(t *testing.T) {
	previous := fetchSystemVoices
	t.Cleanup(func() { fetchSystemVoices = previous })
	fetchSystemVoices = func(context.Context, string) ([]config.SeedVoice, error) {
		return nil, errs.New("byteplus-rtc.docs.request_failed", errs.TypeIO, "directory unavailable")
	}
	cfg := config.Default("voice", "voice-agent", "web")
	cfg.Onboarding = config.NewOnboarding(cfg)
	cfg.Onboarding.TTS = config.OnboardingModule{Provider: "seed", Version: "2.0", Voice: "existing_voice"}
	_, err := voiceResourceOptions(context.Background(), cfg)
	typed, ok := errs.As(err)
	if !ok || typed.Details["voice_discovery"] != "manual" || typed.Details["documentation_url"] != seedSystemVoiceSource("2.0") || cfg.Onboarding.TTS.Voice != "existing_voice" {
		t.Fatal("failed directory discovery lost the saved choice or its recovery source")
	}
}

func TestConfigProvidersRequireAvailableAccountSelections(t *testing.T) {
	for name, provider := range map[string]string{"asr": "google-v2", "llm": "openai", "tts": "minimax"} {
		cfg := config.Default("agent", "voice-agent", "web")
		cfg.Onboarding = config.NewOnboarding(cfg)
		if err := cfg.Set("onboarding."+name+".provider", provider); err != nil {
			t.Fatal(err)
		}
		module := cfg.Onboarding.Module(name)
		if module.Model != "" || module.Voice != "" || module.Region != "" {
			t.Fatalf("provider choice selected unverified resources: %#v", module)
		}
	}
}
