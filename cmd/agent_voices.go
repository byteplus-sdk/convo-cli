// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"convo-cli/internal/config"
	"convo-cli/internal/errs"
	"convo-cli/internal/openapi"
)

const seedClonedVoiceConsole = "https://console.byteplus.com/voice/new/experience/clone?projectName=default"
const seedClonedVoiceGuide = "https://docs.byteplus.com/en/docs/byteplusvoice/voicereplicationopenapi"

func seedVoiceConsoleURL(project string) string {
	return strings.SplitN(seedClonedVoiceConsole, "?", 2)[0] + "?projectName=" + url.QueryEscape(firstNonEmptyString(project, "default"))
}

var fetchClonedVoices = func(ctx context.Context, cfg *config.Config) ([]openapi.BytePlusClonedVoice, error) {
	return newBytePlusResourceClient(cfg).ListClonedVoices(ctx, firstNonEmptyString(cfg.Onboarding.TTS.ResourceProject, "default"))
}

func voiceResourceOptions(ctx context.Context, cfg *config.Config) ([]agentResourceOption, error) {
	m := cfg.Onboarding.TTS
	if m.SeedVoiceCategory() != "system" && m.SeedVoiceCategory() != "cloned" {
		return nil, voiceConfigInvalid("tts.voice_category", "choose system or cloned")
	}
	if m.Version != "1.0" && m.Version != "2.0" {
		return nil, voiceConfigInvalid("tts.version", "choose Seed version 1.0 or 2.0")
	}
	options := []agentResourceOption{}
	if m.SeedVoiceCategory() == "system" {
		voices, err := fetchSystemVoices(ctx, m.Version)
		if err != nil {
			source := seedSystemVoiceSource(m.Version)
			return nil, errs.Wrap(err, "byteplus-rtc.docs.request_failed", "could not load current Seed system voices").WithDetails(map[string]any{"voice_discovery": "manual", "documentation_url": source}).WithHint("open %s, choose a voice, and enter its Speaker ID and name", source)
		}
		for _, voice := range voices {
			options = append(options, agentResourceOption{ID: voice.ID, Name: voice.Name})
		}
		return agentResourceOptions(options), nil
	}
	voices, err := fetchClonedVoices(ctx, cfg)
	if err != nil {
		typed, ok := errs.As(mapOpenAPIError(err))
		if !ok {
			return nil, err
		}
		if typed.Details == nil {
			typed.Details = map[string]any{}
		}
		typed.Details["voice_discovery"] = "manual"
		console := seedVoiceConsoleURL(m.ResourceProject)
		typed.Details["console_url"] = console
		typed.Details["documentation_url"] = seedClonedVoiceGuide
		typed.Hint += fmt.Sprintf(" Open %s, select Voice Library > My Voices, choose an existing trained voice, and copy its Speaker ID and model version. Set tts.voice, tts.voice_name and tts.version; confirm the TTS step to check ICL resource access.", console)
		return nil, typed
	}
	for _, voice := range voices {
		if voice.Available(m.Version) {
			options = append(options, agentResourceOption{ID: voice.SpeakerID, Name: voice.Alias})
		}
	}
	return agentResourceOptions(options), nil
}

func voiceConfigInvalid(field, message string) *errs.Error {
	return errs.New("byteplus-rtc.config.invalid_field", errs.TypeValidation, "%s", message).WithParam("onboarding." + field)
}
