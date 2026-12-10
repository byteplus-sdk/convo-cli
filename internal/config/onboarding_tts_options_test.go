// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import "testing"

func TestOnboardingTTSSpeedUsesProviderContract(t *testing.T) {
	for _, tc := range []struct {
		provider string
		speed    any
		valid    bool
	}{
		{"minimax", 0.5, true}, {"minimax", 2.0, true}, {"minimax", 0.49, false}, {"minimax", 2.01, false}, {"minimax", 0, false}, {"minimax", -1, false}, {"minimax", "fast", false},
		{"elevenlabs", 0.7, true}, {"elevenlabs", 1.2, true}, {"elevenlabs", 0.69, false}, {"elevenlabs", 1.21, false}, {"elevenlabs", "1.1", false},
		{"openai", "1.0", true}, {"openai", 1.0, false}, {"openai", "fast", false},
	} {
		c := readyOnboarding()
		c.Onboarding.TTS = OnboardingModule{Provider: tc.provider, Model: "model", Voice: "voice", Credentials: map[string]string{"APIKey": "${KEY}"}}
		c.Onboarding.Advanced.TTS = map[string]any{"ProviderParams": map[string]any{"Speed": tc.speed}}
		_, err := c.OnboardingRequest()
		if (err == nil) != tc.valid {
			t.Errorf("%s Speed=%v valid=%v: %v", tc.provider, tc.speed, tc.valid, err)
		}
	}
}

func TestOnboardingTTSContextUsesSeedVersion(t *testing.T) {
	for _, tc := range []struct {
		provider, version string
		context           map[string]any
		valid             bool
	}{
		{"minimax", "", map[string]any{"TagParse": true}, false},
		{"minimax", "", map[string]any{"QuoteUserQuestion": true}, false},
		{"minimax", "", map[string]any{}, true},
		{"seed", "1.0", map[string]any{"TagParse": true}, true},
		{"seed", "1.0", map[string]any{"QuoteUserQuestion": true}, false},
		{"seed", "2.0", map[string]any{"QuoteUserQuestion": true}, true},
	} {
		c := readyOnboarding()
		m := &c.Onboarding.TTS
		if tc.provider == "seed" {
			m.Version = tc.version
			if tc.version == "1.0" {
				m.Voice = "en_female_anna_mars_bigtts"
			}
		} else {
			*m = OnboardingModule{Provider: tc.provider, Model: "model", Voice: "voice", Credentials: map[string]string{"APIKey": "${KEY}"}}
		}
		c.Onboarding.Advanced.TTS = map[string]any{"Context": tc.context}
		_, err := c.OnboardingRequest()
		if (err == nil) != tc.valid {
			t.Errorf("%s %s Context=%v valid=%v: %v", tc.provider, tc.version, tc.context, tc.valid, err)
		}
	}
}

func TestOnboardingGoogleSpeakingRateUsesNumericRange(t *testing.T) {
	for _, tc := range []struct {
		rate  any
		valid bool
	}{{0.25, true}, {2.0, true}, {0.24, false}, {2.01, false}, {"fast", false}} {
		c := readyOnboarding()
		c.Onboarding.TTS = OnboardingModule{Provider: "google", Language: "en-US", Voice: "en-US-Chirp3-HD-Aoede", Credentials: map[string]string{"CredentialsJSON": "${JSON}"}}
		c.Onboarding.Advanced.TTS = map[string]any{"ProviderParams": map[string]any{"StreamingAudioConfig": map[string]any{"SpeakingRate": tc.rate}}}
		_, err := c.OnboardingRequest()
		if (err == nil) != tc.valid {
			t.Errorf("Google SpeakingRate=%v valid=%v: %v", tc.rate, tc.valid, err)
		}
	}
}

func TestRealtimeKeepsInactiveVoiceOptionsSeparate(t *testing.T) {
	c := readyOnboarding()
	c.Onboarding.Mode = "realtime"
	c.Onboarding.TTS.Provider = "minimax"
	c.Onboarding.Advanced.TTS = map[string]any{"Context": map[string]any{"TagParse": true}, "ProviderParams": map[string]any{"Speed": "fast"}}
	c.Onboarding.Realtime = OnboardingModule{Provider: "openai", Voice: "alloy", Credentials: map[string]string{"APIKey": "${KEY}"}}
	request, err := c.OnboardingRequest()
	if err != nil || request["Config"] != nil {
		t.Fatalf("Realtime request: %v", err)
	}
}

func TestOnboardingSpeechOptionContainersAreObjects(t *testing.T) {
	for _, params := range []map[string]any{{"Context": nil}, {"ProviderParams": map[string]any{"StreamingAudioConfig": 1}}} {
		c := readyOnboarding()
		c.Onboarding.Advanced.TTS = params
		if _, err := c.OnboardingRequest(); err == nil {
			t.Fatal("speech option container accepted a non-object")
		}
	}
}

func TestOpenAITTSRequestRetainsFixedStringSpeed(t *testing.T) {
	c := readyOnboarding()
	c.Onboarding.TTS = OnboardingModule{Provider: "openai", Model: "tts-1", Voice: "alloy", Credentials: map[string]string{"APIKey": "${KEY}"}}
	request, err := c.OnboardingRequest()
	if err != nil {
		t.Fatal(err)
	}
	speed := request["Config"].(map[string]any)["TTSConfig"].(map[string]any)["ProviderParams"].(map[string]any)["Speed"]
	if speed != "1.0" {
		t.Fatalf("OpenAI request Speed=%v", speed)
	}
	public := SafeOnboardingValue(map[string]any{"version": "2.0", "rate": "1.0", "encoded": `{"APIKey":"private","Speed":"1.0"}`}).(map[string]any)
	if public["version"] != "2.0" || public["rate"] != "1.0" || public["encoded"] != `{"Speed":"1.0"}` {
		t.Fatalf("public strings or encoded credentials: %#v", public)
	}
}
