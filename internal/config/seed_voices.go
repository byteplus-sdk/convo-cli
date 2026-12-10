// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import "strings"

type SeedVoice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

func (m OnboardingModule) SeedVoiceCategory() string {
	if m.VoiceCategory != "" {
		return m.VoiceCategory
	}
	if strings.HasPrefix(m.Voice, "S_") {
		return "cloned"
	}
	return "system"
}

func (m OnboardingModule) SeedTTSResourceID() (string, error) {
	category := m.SeedVoiceCategory()
	if category != "system" && category != "cloned" {
		return "", onboardingInvalid("tts.voice_category", "choose system or cloned")
	}
	if m.Version != "1.0" && m.Version != "2.0" {
		return "", onboardingInvalid("tts.version", "choose Seed version 1.0 or 2.0")
	}
	if category == "system" && strings.HasPrefix(m.Voice, "S_") {
		return "", onboardingInvalid("tts.voice_category", "select cloned for an existing Speaker ID")
	}
	if category == "cloned" && m.Voice != "" && !strings.HasPrefix(m.Voice, "S_") {
		return "", onboardingInvalid("tts.voice", "enter the existing S_ Speaker ID from My Voices")
	}
	if category == "system" && (strings.HasSuffix(m.Voice, "_uranus_bigtts") && m.Version != "2.0" || (strings.HasSuffix(m.Voice, "_mars_bigtts") || strings.HasSuffix(m.Voice, "_moon_bigtts")) && m.Version != "1.0") {
		return "", onboardingInvalid("tts.version", "choose the model version matching the system voice")
	}
	resource := "seed-icl-" + m.Version
	if category == "system" {
		resource = "volc.service_type.1000009"
		if m.Version == "2.0" {
			resource = "seed-tts-2.0"
		}
	}
	if m.ResourceID != "" && m.ResourceID != resource {
		return "", onboardingInvalid("tts.resource_id", "the resource must match the selected voice category and version")
	}
	return resource, nil
}

func (m *OnboardingModule) SyncSeedTTSResource() {
	if m.Provider != "seed" {
		return
	}
	m.ResourceID = ""
	m.ResourceID, _ = m.SeedTTSResourceID()
}
