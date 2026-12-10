// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import "encoding/json"

var onboardingProviders = map[string][]string{
	"asr":      {"seed", "amazon", "google-v1", "google-v2", "gateway"},
	"llm":      {"modelark", "openai", "google", "custom", "bedrock"},
	"tts":      {"seed", "openai", "amazon", "google", "gateway", "elevenlabs", "minimax"},
	"realtime": {"openai"},
}

func (o *Onboarding) validatePublicFields() error {
	if o.Mode != "voice-chat" && o.Mode != "realtime" {
		return onboardingInvalid("mode", "choose voice-chat or realtime")
	}
	if err := o.Realtime.validateRealtimeOptions(); err != nil {
		return err
	}
	for _, name := range []string{"asr", "llm", "tts", "realtime"} {
		m := o.Module(name)
		if m.Provider != "" && !contains(onboardingProviders[name], m.Provider) {
			return onboardingInvalid(name+".provider", "unsupported provider for "+name)
		}
		if m.Provider == "seed" {
			if m.Version != "" && m.Version != "1.0" && m.Version != "2.0" {
				return onboardingInvalid(name+".version", "choose Seed version 1.0 or 2.0")
			}
			if m.AuthMode != "" && m.AuthMode != "application" && m.AuthMode != "api-key" {
				return onboardingInvalid(name+".auth_mode", "choose application or api-key")
			}
			if name == "asr" && m.Language != "" && m.Language != "en-US" && m.Language != "zh-CN" {
				return onboardingInvalid(name+".language", "Seed ASR supports en-US or zh-CN")
			}
			if name == "tts" && m.Version != "" {
				if _, err := m.SeedTTSResourceID(); err != nil {
					return err
				}
			}
		}
		if m.URL != "" && (m.Provider == "custom" || m.Provider == "gateway") {
			scheme := "https"
			if m.Provider == "gateway" {
				scheme = "wss"
			}
			if !OnboardingURL(m.URL, scheme) {
				return onboardingInvalid(name+".url", "enter a secure provider URL without embedded credentials")
			}
		}
		value := *m
		value.Credentials = nil
		if err := validatePublicValue(name, value); err != nil {
			return err
		}
	}
	if o.TTS.VoiceCategory != "" && o.TTS.VoiceCategory != "system" && o.TTS.VoiceCategory != "cloned" {
		return onboardingInvalid("tts.voice_category", "choose system or cloned")
	}
	if o.Avatar.Provider != "" && o.Avatar.Provider != "Akool" {
		return onboardingInvalid("avatar.provider", "choose Akool")
	}
	if o.Features.VisionSource != "" && o.Features.VisionSource != "camera" && o.Features.VisionSource != "screen" {
		return onboardingInvalid("features.vision_source", "choose camera or screen")
	}
	if o.Features.ToolHandlerURL != "" && !OnboardingURL(o.Features.ToolHandlerURL, "https") {
		return onboardingInvalid("features.tool_handler_url", "enter the HTTPS business tool handler URL")
	}
	names := map[string]bool{}
	for _, server := range o.Features.MCP {
		if server.Name == "" || !OnboardingURL(server.URL, "https") || len(server.Tools) == 0 {
			return onboardingInvalid("features.mcp", "enter an MCP name, cloud-accessible HTTPS SSE URL and allowed tools")
		}
		if names[server.Name] || o.Features.WebSearch.Enabled && server.Name == "WebSearch" {
			return onboardingInvalid("features.mcp", "MCP and tool names must be unique")
		}
		names[server.Name] = true
	}
	for _, tool := range o.Features.BusinessTools {
		function, _ := tool["function"].(map[string]any)
		name, _ := function["name"].(string)
		if tool["type"] != "function" || name == "" || names[name] || o.Features.WebSearch.Enabled && name == "WebSearch" {
			return onboardingInvalid("features.business_tools", "provide function tools with unique names")
		}
		names[name] = true
	}
	for _, value := range []struct {
		name  string
		value any
	}{
		{"language", o.Language}, {"role", o.Role}, {"welcome", o.Welcome},
		{"avatar.avatar_id", o.Avatar.AvatarID}, {"features.vision_source", o.Features.VisionSource},
		{"features.tool_handler_url", o.Features.ToolHandlerURL}, {"features.mcp", o.Features.MCP},
	} {
		if err := validatePublicValue(value.name, value.value); err != nil {
			return err
		}
	}
	return o.validateSubtitles()
}

func validatePublicValue(name string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return onboardingInvalid(name, "configuration requires valid JSON values")
	}
	var fields any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return onboardingInvalid(name, "configuration requires valid JSON values")
	}
	if hasOnboardingSecret(fields, "") {
		return onboardingInvalid(name, "credential environment references belong in credentials")
	}
	return nil
}
