// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import (
	"strings"
	"testing"
)

func TestSeedVoiceRequestsMatchCategoryVersionAndAuthorization(t *testing.T) {
	for _, tc := range []struct{ category, version, voice, resource string }{{"system", "1.0", "en_female_anna_mars_bigtts", "volc.service_type.1000009"}, {"system", "2.0", "en_female_stokie_uranus_bigtts", "seed-tts-2.0"}, {"cloned", "1.0", "S_guide", "seed-icl-1.0"}, {"cloned", "2.0", "S_guide", "seed-icl-2.0"}, {"", "2.0", "S_legacy", "seed-icl-2.0"}} {
		for _, auth := range []string{"api-key", "application"} {
			t.Run(tc.category+tc.version+auth, func(t *testing.T) {
				c := readyOnboarding()
				m := &c.Onboarding.TTS
				m.VoiceCategory = tc.category
				m.Version = tc.version
				m.Voice = tc.voice
				m.AuthMode = auth
				m.AppID = "speech-app"
				m.SyncSeedTTSResource()
				if auth == "application" {
					m.Credentials = map[string]string{"token": "${TTS_TOKEN}"}
				}
				request, err := c.OnboardingSpeechRequest("tts")
				if err != nil {
					t.Fatal(err)
				}
				params := request["ProviderParams"].(map[string]any)
				if params["ResourceId"] != tc.resource || params["audio"].(map[string]any)["voice_type"] != tc.voice || m.ResourceID != tc.resource {
					t.Fatalf("voice request=%#v", params)
				}
				if strings.Contains(params["app"].(map[string]any)["appid"].(string), "${") {
					t.Fatal("public request contains credential references")
				}
			})
		}
	}
}

func TestSeedVoiceRejectsMismatchedCategoryAndResource(t *testing.T) {
	for _, m := range []OnboardingModule{{VoiceCategory: "cloned", Version: "2.0", Voice: "en_female_stokie_uranus_bigtts"}, {VoiceCategory: "system", Version: "1.0", Voice: "S_guide"}, {VoiceCategory: "system", Version: "1.0", Voice: "en_female_stokie_uranus_bigtts"}, {VoiceCategory: "cloned", Version: "2.0", Voice: "S_guide", ResourceID: "seed-tts-2.0"}} {
		if _, err := m.SeedTTSResourceID(); err == nil {
			t.Fatalf("mismatched voice accepted: %#v", m)
		}
	}
}
