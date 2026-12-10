// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import (
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"strings"

	"convo-cli/internal/errs"
)

type Onboarding struct {
	Language string             `json:"language" yaml:"language"`
	Mode     string             `json:"mode" yaml:"mode"`
	ASR      OnboardingModule   `json:"asr" yaml:"asr"`
	LLM      OnboardingModule   `json:"llm" yaml:"llm"`
	TTS      OnboardingModule   `json:"tts" yaml:"tts"`
	Realtime OnboardingModule   `json:"realtime" yaml:"realtime"`
	Role     string             `json:"role" yaml:"role"`
	Welcome  string             `json:"welcome" yaml:"welcome"`
	Avatar   OnboardingAvatar   `json:"avatar" yaml:"avatar"`
	Features OnboardingFeatures `json:"features" yaml:"features"`
	Advanced OnboardingAdvanced `json:"advanced" yaml:"advanced"`
	Template OnboardingTemplate `json:"template" yaml:"template"`
}

type OnboardingTemplate struct {
	Repository  string `json:"repository" yaml:"repository"`
	Commit      string `json:"commit" yaml:"commit"`
	SHA256      string `json:"sha256" yaml:"sha256"`
	ArchivePath string `json:"archive_path,omitempty" yaml:"archive_path,omitempty"`
}

type OnboardingModule struct {
	Provider        string            `json:"provider" yaml:"provider"`
	AuthMode        string            `json:"auth_mode,omitempty" yaml:"auth_mode,omitempty"`
	Version         string            `json:"version,omitempty" yaml:"version,omitempty"`
	AppID           string            `json:"app_id,omitempty" yaml:"app_id,omitempty"`
	AppName         string            `json:"app_name,omitempty" yaml:"app_name,omitempty"`
	ResourceProject string            `json:"resource_project,omitempty" yaml:"resource_project,omitempty"`
	EndpointID      string            `json:"endpoint_id,omitempty" yaml:"endpoint_id,omitempty"`
	EndpointName    string            `json:"endpoint_name,omitempty" yaml:"endpoint_name,omitempty"`
	APIKeyID        string            `json:"api_key_id,omitempty" yaml:"api_key_id,omitempty"`
	APIKeyName      string            `json:"api_key_name,omitempty" yaml:"api_key_name,omitempty"`
	Model           string            `json:"model,omitempty" yaml:"model,omitempty"`
	Region          string            `json:"region,omitempty" yaml:"region,omitempty"`
	Language        string            `json:"language,omitempty" yaml:"language,omitempty"`
	URL             string            `json:"url,omitempty" yaml:"url,omitempty"`
	RecognizerPath  string            `json:"recognizer_path,omitempty" yaml:"recognizer_path,omitempty"`
	Voice           string            `json:"voice,omitempty" yaml:"voice,omitempty"`
	VoiceCategory   string            `json:"voice_category,omitempty" yaml:"voice_category,omitempty"`
	VoiceName       string            `json:"voice_name,omitempty" yaml:"voice_name,omitempty"`
	VoiceSource     string            `json:"voice_source,omitempty" yaml:"voice_source,omitempty"`
	ResourceID      string            `json:"resource_id,omitempty" yaml:"resource_id,omitempty"`
	ToolCalls       bool              `json:"tool_calls" yaml:"tool_calls"`
	Vision          bool              `json:"vision" yaml:"vision"`
	Credentials     map[string]string `json:"credentials,omitempty" yaml:"credentials,omitempty"`
	Temperature     *float64          `json:"temperature,omitempty" yaml:"temperature,omitempty"`
	TurnDetection   map[string]any    `json:"turn_detection,omitempty" yaml:"turn_detection,omitempty"`
	AccessChecked   bool              `json:"access_checked" yaml:"access_checked"`
}

type OnboardingAvatar struct {
	Enabled     bool              `json:"enabled" yaml:"enabled"`
	Provider    string            `json:"provider,omitempty" yaml:"provider,omitempty"`
	AvatarID    string            `json:"avatar_id,omitempty" yaml:"avatar_id,omitempty"`
	Credentials map[string]string `json:"credentials,omitempty" yaml:"credentials,omitempty"`
}

type OnboardingMCP struct {
	Name  string   `json:"name" yaml:"name"`
	URL   string   `json:"url" yaml:"url"`
	Tools []string `json:"tools" yaml:"tools"`
}

type OnboardingWebSearch struct {
	Enabled     bool              `json:"enabled" yaml:"enabled"`
	AgentID     string            `json:"agent_id,omitempty" yaml:"agent_id,omitempty"`
	Credentials map[string]string `json:"credentials,omitempty" yaml:"credentials,omitempty"`
}

type OnboardingFeatures struct {
	Subtitles      bool                `json:"subtitles" yaml:"subtitles"`
	SubtitleMode   *int                `json:"subtitle_mode,omitempty" yaml:"subtitle_mode,omitempty"`
	Interrupt      bool                `json:"interrupt" yaml:"interrupt"`
	Vision         bool                `json:"vision" yaml:"vision"`
	VisionSource   string              `json:"vision_source,omitempty" yaml:"vision_source,omitempty"`
	ImageQA        bool                `json:"image_qa" yaml:"image_qa"`
	MCP            []OnboardingMCP     `json:"mcp,omitempty" yaml:"mcp,omitempty"`
	WebSearch      OnboardingWebSearch `json:"web_search" yaml:"web_search"`
	BusinessTools  []map[string]any    `json:"business_tools,omitempty" yaml:"business_tools,omitempty"`
	ToolHandlerURL string              `json:"tool_handler_url,omitempty" yaml:"tool_handler_url,omitempty"`
	Credentials    map[string]string   `json:"credentials,omitempty" yaml:"credentials,omitempty"`
}

type OnboardingAdvanced struct {
	ASR         map[string]any    `json:"asr,omitempty" yaml:"asr,omitempty"`
	LLM         map[string]any    `json:"llm,omitempty" yaml:"llm,omitempty"`
	TTS         map[string]any    `json:"tts,omitempty" yaml:"tts,omitempty"`
	Agent       map[string]any    `json:"agent,omitempty" yaml:"agent,omitempty"`
	Credentials map[string]string `json:"credentials,omitempty" yaml:"credentials,omitempty"`
}

func NewOnboarding(c *Config) *Onboarding {
	return &Onboarding{
		Language: "en-US", Mode: "voice-chat",
		Role: "You are a helpful voice assistant.", Welcome: "Hello! How can I help you?",
		Features: OnboardingFeatures{Subtitles: c.Features.Subtitles, Interrupt: c.Features.Interrupt},
	}
}

func (o *Onboarding) Module(name string) *OnboardingModule {
	switch name {
	case "asr":
		return &o.ASR
	case "llm":
		return &o.LLM
	case "tts":
		return &o.TTS
	case "realtime":
		return &o.Realtime
	}
	return nil
}

var onboardingEnvReference = regexp.MustCompile(`^\$\{[A-Za-z_][A-Za-z0-9_]*\}$`)

func IsOnboardingEnvReference(value string) bool { return onboardingEnvReference.MatchString(value) }

func onboardingInvalid(field, message string) error {
	return errs.New("byteplus-rtc.config.invalid_field", errs.TypeValidation, "%s", message).WithParam("onboarding." + field)
}

func onboardingMissing(field string) error {
	return errs.New("byteplus-rtc.config.missing_field", errs.TypeValidation, "configure %s", field).WithParam("onboarding." + field)
}

func OnboardingURL(value, scheme string) bool {
	u, err := url.Parse(value)
	return err == nil && u.Scheme == scheme && u.Host != "" && u.User == nil && u.Fragment == "" && !strings.ContainsAny(value, "\\ \r\n\t")
}

func (o *Onboarding) ValidateSection(name string) error {
	if o.Mode != "voice-chat" && o.Mode != "realtime" {
		return onboardingInvalid("mode", "choose voice-chat or realtime")
	}
	var err error
	switch name {
	case "language":
		if strings.TrimSpace(o.Language) == "" {
			return onboardingMissing("language")
		}
	case "asr", "llm", "tts", "realtime":
		err = o.validateModule(name)
	case "avatar":
		if o.Avatar.Enabled {
			if o.Avatar.Provider != "Akool" {
				return onboardingInvalid("avatar.provider", "choose Akool")
			}
			if o.Avatar.AvatarID == "" {
				return onboardingMissing("avatar.avatar_id")
			}
			if o.Avatar.Credentials["APIKey"] == "" {
				return onboardingMissing("avatar.credentials.APIKey")
			}
		}
	case "features":
		err = o.validateFeatures()
	case "advanced":
		advanced := *o
		if o.Mode == "realtime" {
			advanced.Advanced = OnboardingAdvanced{Agent: o.Advanced.Agent, Credentials: o.Advanced.Credentials}
		}
		err = advanced.validateAdvanced()
		if err == nil && o.Advanced.Agent["ServerMessageURLForRTS"] != nil && o.Advanced.Credentials["ServerMessageSignatureForRTS"] == "" {
			err = onboardingMissing("advanced.credentials.ServerMessageSignatureForRTS")
		}
	default:
		return onboardingInvalid("section", "unknown voice configuration section")
	}
	if err != nil {
		return err
	}
	return o.ValidateCredentials()
}

func (o *Onboarding) Validate() error {
	active := *o
	sections := []string{"language", "asr", "llm", "tts", "avatar", "features", "advanced"}
	if o.Mode == "realtime" {
		active.ASR, active.LLM, active.TTS = OnboardingModule{}, OnboardingModule{}, OnboardingModule{}
		active.Avatar, active.Features = OnboardingAvatar{}, OnboardingFeatures{}
		active.Advanced = OnboardingAdvanced{Agent: o.Advanced.Agent, Credentials: o.Advanced.Credentials}
		sections = []string{"language", "realtime", "advanced"}
	} else {
		active.Realtime = OnboardingModule{}
	}
	if err := active.ValidatePublic(); err != nil {
		return err
	}
	for _, name := range sections {
		if err := active.ValidateSection(name); err != nil {
			return err
		}
	}
	return nil
}

func (o *Onboarding) ValidateCredentials() error {
	for name, values := range map[string]map[string]string{
		"asr": o.ASR.Credentials, "llm": o.LLM.Credentials, "tts": o.TTS.Credentials,
		"realtime": o.Realtime.Credentials, "avatar": o.Avatar.Credentials, "features.web_search": o.Features.WebSearch.Credentials,
		"features": o.Features.Credentials, "advanced": o.Advanced.Credentials,
	} {
		for key, value := range values {
			if !IsOnboardingEnvReference(value) {
				return onboardingInvalid(name+".credentials."+key, "credentials require an environment reference")
			}
		}
	}
	return nil
}

func (o *Onboarding) validateModule(name string) error {
	m := o.Module(name)
	if name == "realtime" && m.Credentials["APIKey"] == "" && m.Credentials["Token"] != "" {
		m.Credentials["APIKey"] = m.Credentials["Token"]
	}
	if m.Provider == "" {
		return onboardingMissing(name + ".provider")
	}
	if !contains(onboardingProviders[name], m.Provider) {
		return onboardingInvalid(name+".provider", "unsupported provider for "+name)
	}
	require := func(fields ...string) error {
		for i := 0; i < len(fields); i += 2 {
			if strings.TrimSpace(fields[i+1]) == "" {
				return onboardingMissing(name + "." + fields[i])
			}
		}
		return nil
	}
	var err error
	switch m.Provider {
	case "seed":
		if name == "tts" {
			if _, err := m.SeedTTSResourceID(); err != nil {
				return err
			}
		} else if m.Version != "1.0" && m.Version != "2.0" {
			return onboardingInvalid(name+".version", "choose Seed version 1.0 or 2.0")
		}
		switch m.AuthMode {
		case "api-key":
			err = require("credentials.ApiKey", m.Credentials["ApiKey"])
		case "application":
			err = require("app_id", m.AppID)
		default:
			return onboardingInvalid(name+".auth_mode", "choose application or api-key")
		}
	case "modelark":
		err = require("endpoint_id", m.EndpointID, "api_key_id", m.APIKeyID)
	case "amazon":
		err = require("credentials.ID", m.Credentials["ID"], "credentials.Secret", m.Credentials["Secret"], "region", m.Region)
		if err == nil && name == "tts" {
			err = require("language", m.Language)
		}
	case "bedrock":
		err = require("credentials.AccessKeyId", m.Credentials["AccessKeyId"], "credentials.SecretAccessKey", m.Credentials["SecretAccessKey"], "region", m.Region, "model", m.Model)
	case "google-v1":
		err = require("credentials.CredentialsJSON", m.Credentials["CredentialsJSON"], "language", m.Language)
	case "google-v2":
		err = require("credentials.CredentialsJSON", m.Credentials["CredentialsJSON"], "recognizer_path", m.RecognizerPath)
	case "google":
		if name == "tts" {
			err = require("credentials.CredentialsJSON", m.Credentials["CredentialsJSON"], "language", m.Language)
		} else {
			err = require("credentials.APIKey", m.Credentials["APIKey"], "model", m.Model)
		}
	case "openai", "custom", "elevenlabs", "minimax", "gateway":
		err = require("credentials.APIKey", m.Credentials["APIKey"])
		if err == nil && m.Provider != "gateway" && name != "realtime" {
			err = require("model", m.Model)
		}
	}
	if err != nil {
		return err
	}
	if name == "tts" || name == "realtime" {
		if err := require("voice", m.Voice); err != nil {
			return err
		}
	}
	if name == "llm" || name == "realtime" {
		if strings.TrimSpace(o.Role) == "" {
			return onboardingMissing("role")
		}
	}
	if m.Provider == "custom" && !OnboardingURL(m.URL, "https") {
		return onboardingInvalid(name+".url", "enter an HTTPS URL without embedded credentials")
	}
	if m.Provider == "gateway" && !OnboardingURL(m.URL, "wss") {
		return onboardingInvalid(name+".url", "enter a wss:// URL without embedded credentials")
	}
	if m.Provider == "seed" && name == "asr" && m.Language != "en-US" && m.Language != "zh-CN" {
		return onboardingInvalid(name+".language", "Seed ASR supports en-US or zh-CN")
	}
	if name == "realtime" {
		return m.validateRealtimeOptions()
	}
	return nil
}

func (m OnboardingModule) validateRealtimeOptions() error {
	if m.Voice != "" && !contains([]string{"alloy", "ash", "ballad", "coral", "echo", "sage", "shimmer", "verse"}, m.Voice) {
		return onboardingInvalid("realtime.voice", "choose alloy, ash, ballad, coral, echo, sage, shimmer or verse")
	}
	if m.Temperature != nil {
		n, ok := number(*m.Temperature)
		if !ok || n < 0.6 || n > 1.2 {
			return onboardingInvalid("realtime.temperature", "choose a temperature between 0.6 and 1.2")
		}
	}
	for key, value := range m.TurnDetection {
		switch key {
		case "Type":
			if value != "server_vad" {
				return onboardingInvalid("realtime.turn_detection.Type", "choose server_vad")
			}
		case "Threshold":
			n, ok := number(value)
			if !ok || n < 0 || n > 1 {
				return onboardingInvalid("realtime.turn_detection.Threshold", "choose a threshold between 0 and 1")
			}
		case "PrefixPaddingMs", "SilenceDurationMs":
			n, ok := number(value)
			if !ok || n < 0 || n != float64(int(n)) {
				return onboardingInvalid("realtime.turn_detection."+key, "enter a non-negative duration")
			}
		default:
			return onboardingInvalid("realtime.turn_detection."+key, "unsupported Realtime turn detection field")
		}
	}
	return nil
}

func (o *Onboarding) validateFeatures() error {
	f := o.Features
	if (f.Vision || f.ImageQA) && !o.LLM.Vision {
		return onboardingInvalid("llm.vision", "confirm that the selected model supports images")
	}
	if f.Vision && f.VisionSource != "camera" && f.VisionSource != "screen" {
		return onboardingInvalid("features.vision_source", "choose camera or screen")
	}
	if (len(f.MCP) > 0 || f.WebSearch.Enabled || len(f.BusinessTools) > 0) && !o.LLM.ToolCalls {
		return onboardingInvalid("llm.tool_calls", "confirm that the selected model supports tool calling")
	}
	if len(f.MCP) > 0 && o.LLM.Provider != "modelark" && o.LLM.Provider != "custom" {
		return onboardingInvalid("features.mcp", "MCP requires ModelArk or a compatible API with tool calling")
	}
	names := map[string]bool{}
	for _, server := range f.MCP {
		if server.Name == "" || !OnboardingURL(server.URL, "https") || len(server.Tools) == 0 {
			return onboardingInvalid("features.mcp", "enter an MCP name, cloud-accessible HTTPS SSE URL and allowed tools")
		}
		if names[server.Name] || f.WebSearch.Enabled && server.Name == "WebSearch" {
			return onboardingInvalid("features.mcp", "MCP and tool names must be unique")
		}
		names[server.Name] = true
	}
	if f.WebSearch.Enabled && (f.WebSearch.AgentID == "" || f.WebSearch.Credentials["APIKey"] == "") {
		return onboardingMissing("features.web_search.agent_id/credentials.APIKey")
	}
	if len(f.BusinessTools) > 0 {
		if o.LLM.Provider != "modelark" {
			return onboardingInvalid("features.business_tools", "server tool callbacks require ModelArk")
		}
		if !OnboardingURL(f.ToolHandlerURL, "https") {
			return onboardingInvalid("features.tool_handler_url", "enter the HTTPS business tool handler URL")
		}
		if f.Credentials["ServerMessageSignature"] == "" {
			return onboardingMissing("features.credentials.ServerMessageSignature")
		}
		for _, tool := range f.BusinessTools {
			fn, _ := tool["function"].(map[string]any)
			name, _ := fn["name"].(string)
			if tool["type"] != "function" || name == "" || names[name] || f.WebSearch.Enabled && name == "WebSearch" {
				return onboardingInvalid("features.business_tools", "provide function tools with unique names")
			}
			names[name] = true
		}
	}
	return o.validateSubtitles()
}

func (o *Onboarding) validateSubtitles() error {
	f := o.Features
	if f.SubtitleMode != nil && (*f.SubtitleMode < 0 || *f.SubtitleMode > 3) {
		return onboardingInvalid("features.subtitle_mode", "choose Web subtitle mode 0, 1 or 3")
	}
	if f.Subtitles && f.SubtitleMode != nil && *f.SubtitleMode == 2 {
		return errs.New("byteplus-rtc.config.invalid_field", errs.TypeValidation, "the current Web Demo does not support word highlighting; choose standard subtitles (mode 1)").WithParam("onboarding.features.subtitle_mode").
			WithDetails(map[string]any{"platform": "web", "supported_modes": []int{0, 1, 3}, "recommended_mode": 1, "audio_frame_metadata_available": false, "documentation_url": "https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1337284#b30890d9"})
	}
	if o.Avatar.Enabled && f.SubtitleMode != nil && *f.SubtitleMode != 1 {
		return onboardingInvalid("features.subtitle_mode", "Akool requires fast subtitles (mode 1)")
	}
	mode := 1
	if f.SubtitleMode != nil {
		mode = *f.SubtitleMode
	}
	if active, ok := o.Advanced.TTS["AutoActive"].(bool); ok && !active && f.Subtitles && (mode == 0 || mode == 1) {
		return onboardingInvalid("features.subtitle_mode", "subtitle modes 0 and 1 require active TTS; enable TTS or choose mode 3")
	}
	return nil
}

func (o *Onboarding) validateAdvanced() error {
	allowed := map[string][]string{
		"asr":   {"VADConfig", "VolumeGain", "TurnDetectionMode", "SeedASRParameters", "ContextHistoryLength"},
		"llm":   {"Temperature", "TopP", "MaxTokens", "MaxCompletionTokens", "HistoryLength", "ThinkingType", "ReasoningEffort", "UserPrompts", "VisionConfig"},
		"tts":   {"ProviderParams", "IgnoreBracketText", "Context", "AutoActive"},
		"agent": {"ServerMessageURLForRTS", "EnableConversationStateCallback", "AnsMode"},
	}
	groups := map[string]map[string]any{"asr": o.Advanced.ASR, "llm": o.Advanced.LLM, "tts": o.Advanced.TTS, "agent": o.Advanced.Agent}
	for name, values := range groups {
		for key, value := range values {
			if !contains(allowed[name], key) {
				return onboardingInvalid("advanced."+name+"."+key, "unsupported advanced field")
			}
			if hasOnboardingSecret(value, key) {
				return onboardingInvalid("advanced."+name+"."+key, "use scoped credential environment references")
			}
		}
	}
	if o.Advanced.LLM["MaxTokens"] != nil && o.Advanced.LLM["MaxCompletionTokens"] != nil {
		return onboardingInvalid("advanced.llm", "choose one output budget: MaxTokens or MaxCompletionTokens")
	}
	for _, rule := range []struct {
		field             string
		low, high         float64
		integer, skipNull bool
		message           string
	}{
		{"llm.MaxTokens", 1, math.Inf(1), true, false, "enter a valid integer budget"},
		{"llm.MaxCompletionTokens", 1, math.Inf(1), true, false, "enter a valid integer budget"},
		{"llm.HistoryLength", 0, math.Inf(1), true, false, "enter a valid integer budget"},
		{"agent.AnsMode", 0, 3, true, true, "choose noise suppression 0, 1, 2 or 3"},
		{"asr.ContextHistoryLength", 0, 20, true, true, "enter an integer in the supported range"},
		{"asr.TurnDetectionMode", 0, 1, true, true, "enter an integer in the supported range"},
		{"llm.Temperature", 0, 1, false, true, "enter a value in the documented range"},
		{"llm.TopP", 0, 1, false, true, "enter a value in the documented range"},
	} {
		group, key, _ := strings.Cut(rule.field, ".")
		value, exists := groups[group][key]
		if !exists || value == nil && rule.skipNull {
			continue
		}
		n, ok := number(value)
		if !ok || n < rule.low || n > rule.high || rule.integer && n != float64(int(n)) || rule.field == "llm.Temperature" && n == 0 {
			return onboardingInvalid("advanced."+rule.field, rule.message)
		}
	}
	if value, exists := o.Advanced.LLM["ReasoningEffort"]; exists && !contains([]string{"minimal", "low", "medium", "high"}, asString(value)) {
		return onboardingInvalid("advanced.llm.ReasoningEffort", "choose minimal, low, medium or high")
	}
	if value, exists := o.Advanced.LLM["ThinkingType"]; exists && !contains([]string{"enabled", "disabled", "auto"}, asString(value)) {
		return onboardingInvalid("advanced.llm.ThinkingType", "choose enabled, disabled or auto")
	}
	if value := o.Advanced.Agent["ServerMessageURLForRTS"]; value != nil && !OnboardingURL(asString(value), "https") {
		return onboardingInvalid("advanced.agent.ServerMessageURLForRTS", "enter an HTTPS callback URL")
	}
	if vad, exists := o.Advanced.ASR["VADConfig"]; exists {
		fields, ok := vad.(map[string]any)
		if !ok {
			return onboardingInvalid("advanced.asr.VADConfig", "enter a VADConfig object")
		}
		for key, value := range fields {
			switch key {
			case "SilenceTime":
				n, ok := number(value)
				if !ok || n < 500 || n >= 3000 || n != float64(int(n)) {
					return onboardingInvalid("advanced.asr.VADConfig.SilenceTime", "choose an integer silence duration from 500 to 2999 ms")
				}
			case "AIVAD":
				if _, ok := value.(bool); !ok {
					return onboardingInvalid("advanced.asr.VADConfig.AIVAD", "choose true or false")
				}
			default:
				return onboardingInvalid("advanced.asr.VADConfig."+key, "unsupported turn detection field")
			}
		}
	}
	if value := o.Advanced.LLM["VisionConfig"]; value != nil {
		if err := validateOnboardingVision(value); err != nil {
			return err
		}
	}
	if value := o.Advanced.TTS["AutoActive"]; value != nil {
		if _, ok := value.(bool); !ok {
			return onboardingInvalid("advanced.tts.AutoActive", "choose true or false")
		}
	}
	if value, exists := o.Advanced.TTS["ProviderParams"]; exists {
		params, ok := value.(map[string]any)
		if !ok || params == nil {
			return onboardingInvalid("advanced.tts.ProviderParams", "enter a provider parameter object")
		}
		for key, value := range params {
			switch key {
			case "audio":
				audio, ok := value.(map[string]any)
				if !ok {
					return onboardingInvalid("advanced.tts.ProviderParams.audio", "enter an audio parameter object")
				}
				for name, v := range audio {
					switch name {
					case "speech_rate":
						n, ok := number(v)
						if !ok || n < -50 || n > 100 || n != float64(int(n)) {
							return onboardingInvalid("advanced.tts.ProviderParams.audio.speech_rate", "choose an integer speech rate from -50 to 100")
						}
					case "pitch_rate":
						n, ok := number(v)
						if !ok || n < -12 || n > 12 {
							return onboardingInvalid("advanced.tts.ProviderParams.audio.pitch_rate", "choose a pitch rate from -12 to 12")
						}
					default:
						return onboardingInvalid("advanced.tts.ProviderParams.audio."+name, "unsupported audio parameter")
					}
				}
			case "Speed":
				if o.Mode != "realtime" {
					if err := validateOnboardingTTSSpeed(o.TTS.Provider, value); err != nil {
						return err
					}
				}
			case "StreamingAudioConfig":
				if o.Mode != "realtime" {
					if err := validateOnboardingGoogleSpeechRate(o.TTS.Provider, value); err != nil {
						return err
					}
				}
			case "OutputAudioPitchRate", "OutputAudioSpeedRate", "OutputAudioVolume", "ExtraData", "SeedTTSParameters":
			default:
				return onboardingInvalid("advanced.tts.ProviderParams."+key, "unsupported advanced TTS parameter")
			}
		}
	}
	if value := o.Advanced.TTS["IgnoreBracketText"]; value != nil {
		var values []any
		switch v := value.(type) {
		case []any:
			values = v
		case []int:
			for _, n := range v {
				values = append(values, n)
			}
		default:
			return onboardingInvalid("advanced.tts.IgnoreBracketText", "enter bracket filters as an array; [2,4] filters () and []")
		}
		for _, v := range values {
			n, ok := number(v)
			if !ok || n < 1 || n > 5 || n != float64(int(n)) {
				return onboardingInvalid("advanced.tts.IgnoreBracketText", "choose bracket filters 1 through 5")
			}
		}
	}
	if value, exists := o.Advanced.TTS["Context"]; exists && o.Mode != "realtime" {
		params, ok := value.(map[string]any)
		if !ok {
			return onboardingInvalid("advanced.tts.Context", "enter a Context object")
		}
		if len(params) > 0 {
			if o.TTS.Provider != "seed" {
				return onboardingInvalid("advanced.tts.Context", "TTS context settings require Seed Speech; clear Context or select Seed Speech")
			}
			if _, exists := params["QuoteUserQuestion"]; exists && o.TTS.Version != "2.0" {
				return onboardingInvalid("advanced.tts.Context.QuoteUserQuestion", "QuoteUserQuestion requires Seed TTS 2.0; remove it or choose version 2.0")
			}
		}
		for key, value := range params {
			if key != "TagParse" && key != "QuoteUserQuestion" {
				return onboardingInvalid("advanced.tts.Context."+key, "unsupported TTS context field")
			}
			if _, ok := value.(bool); !ok {
				return onboardingInvalid("advanced.tts.Context."+key, "choose true or false")
			}
		}
	}
	if _, err := json.Marshal(o.Advanced); err != nil {
		return onboardingInvalid("advanced", "advanced settings require valid JSON values")
	}
	return nil
}

func validateOnboardingVision(value any) error {
	vision, ok := value.(map[string]any)
	if !ok {
		return onboardingInvalid("advanced.llm.VisionConfig", "enter a vision configuration object")
	}
	for key, value := range vision {
		switch key {
		case "Enable":
			if _, ok := value.(bool); !ok {
				return onboardingInvalid("advanced.llm.VisionConfig.Enable", "choose true or false")
			}
		case "SnapshotConfig":
			snap, ok := value.(map[string]any)
			if !ok {
				return onboardingInvalid("advanced.llm.VisionConfig.SnapshotConfig", "enter a snapshot configuration object")
			}
			for k, v := range snap {
				if k == "Width" {
					return onboardingInvalid("advanced.llm.VisionConfig.SnapshotConfig.Width", "set Height; frame width follows the source aspect ratio")
				}
				if k == "ImageDetail" {
					if !contains([]string{"high", "low", "auto"}, asString(v)) {
						return onboardingInvalid("advanced.llm.VisionConfig.SnapshotConfig.ImageDetail", "choose high, low or auto")
					}
					continue
				}
				limits := map[string][2]float64{"StreamType": {0, 1}, "Height": {0, 1792}, "Interval": {100, 5000}, "ImagesLimit": {0, 50}}
				bounds, exists := limits[k]
				n, valid := number(v)
				if !exists || !valid || n < bounds[0] || n > bounds[1] || n != float64(int(n)) {
					return onboardingInvalid("advanced.llm.VisionConfig.SnapshotConfig."+k, "enter a supported snapshot value")
				}
			}
		case "StorageConfig":
			storage, ok := value.(map[string]any)
			if !ok {
				return onboardingInvalid("advanced.llm.VisionConfig.StorageConfig", "enter a storage configuration object")
			}
			for k := range storage {
				if k != "Type" && k != "TosConfig" {
					return onboardingInvalid("advanced.llm.VisionConfig.StorageConfig."+k, "unsupported storage field")
				}
			}
			if mode, exists := storage["Type"]; exists {
				n, ok := number(mode)
				if !ok || n < 0 || n > 1 || n != float64(int(n)) {
					return onboardingInvalid("advanced.llm.VisionConfig.StorageConfig.Type", "choose storage type 0 or 1")
				}
				if n == 1 {
					tos, ok := storage["TosConfig"].(map[string]any)
					if !ok || asString(tos["AccountId"]) == "" || asString(tos["Bucket"]) == "" {
						return onboardingMissing("advanced.llm.VisionConfig.StorageConfig.TosConfig.AccountId/Bucket")
					}
				}
			}
		default:
			return onboardingInvalid("advanced.llm.VisionConfig."+key, "unsupported vision field")
		}
	}
	return nil
}

func (o *Onboarding) ValidatePublic() error {
	if err := o.ValidateCredentials(); err != nil {
		return err
	}
	if err := o.validatePublicFields(); err != nil {
		return err
	}
	return o.validateAdvanced()
}

func number(value any) (float64, bool) {
	var n float64
	switch v := value.(type) {
	case float64:
		n = v
	case int:
		n = float64(v)
	case int64:
		n = float64(v)
	case json.Number:
		var err error
		n, err = v.Float64()
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return n, !math.IsNaN(n) && !math.IsInf(n, 0)
}
func asString(value any) string { s, _ := value.(string); return s }

func hasOnboardingSecret(value any, key string) bool {
	if sensitiveOnboardingKey(key) {
		return true
	}
	switch v := value.(type) {
	case string:
		if strings.Contains(v, "${") {
			return true
		}
		var nested any
		if json.Unmarshal([]byte(v), &nested) == nil {
			if _, ok := nested.(string); !ok {
				return hasOnboardingSecret(nested, "")
			}
		}
	case map[string]any:
		for k, x := range v {
			if hasOnboardingSecret(x, k) {
				return true
			}
		}
	case []any:
		for _, x := range v {
			if hasOnboardingSecret(x, "") {
				return true
			}
		}
	}
	return false
}

func sensitiveOnboardingKey(key string) bool {
	k := strings.ToLower(strings.ReplaceAll(key, "_", ""))
	return k == "credentials" || k == "credential" || k == "apikey" || k == "accesskeyid" || k == "secretaccesskey" || k == "secret" || k == "token" || k == "accesstoken" || k == "credentialsjson" || k == "servermessagesignatureforrts" || k == "servermessagesignature" || k == "authorization" || k == "appkey" || k == "secretkey" || k == "clientsecret"
}

func SafeOnboardingValue(value any) any {
	raw, _ := json.Marshal(value)
	var result any
	_ = json.Unmarshal(raw, &result)
	var clean func(any) any
	clean = func(value any) any {
		switch v := value.(type) {
		case map[string]any:
			for k, x := range v {
				if sensitiveOnboardingKey(k) {
					delete(v, k)
					continue
				}
				if s, ok := x.(string); ok && strings.Contains(s, "${") {
					delete(v, k)
					continue
				}
				v[k] = clean(x)
			}
			return v
		case []any:
			for i, x := range v {
				v[i] = clean(x)
			}
			return v
		case string:
			if strings.Contains(v, "${") {
				return ""
			}
			var nested any
			if json.Unmarshal([]byte(v), &nested) == nil {
				switch nested.(type) {
				case map[string]any, []any:
					raw, _ := json.Marshal(clean(nested))
					return string(raw)
				}
			}
		}
		return value
	}
	return clean(result)
}

func (c *Config) OnboardingRequest() (map[string]any, error) {
	if c.Onboarding == nil {
		return nil, onboardingMissing("onboarding")
	}
	o := c.Onboarding
	if err := o.Validate(); err != nil {
		return nil, err
	}
	appID, missing := ResolveEnv(c.RTC.AppID)
	if appID == "" || len(missing) > 0 {
		return nil, onboardingMissing("rtc.app_id")
	}
	if err := ValidateIdentity("rtc.room_id", c.RTC.RoomID); err != nil {
		return nil, err
	}
	if err := ValidateIdentity("rtc.user_id", c.RTC.UserID); err != nil {
		return nil, err
	}
	if err := ValidateIdentity("agent.user_id", c.Agent.UserID); err != nil {
		return nil, err
	}
	if c.Agent.UserID == c.RTC.UserID {
		return nil, onboardingInvalid("agent.user_id", "the AI agent and real user require different IDs")
	}
	agent := map[string]any{"UserID": c.Agent.UserID, "TargetUserID": []string{firstOnboarding(c.Agent.TargetUserID, c.RTC.UserID)}, "WelcomeMessage": o.Welcome}
	mergeOnboarding(agent, o.Advanced.Agent)
	request := map[string]any{"AppId": appID, "RoomId": c.RTC.RoomID, "TaskId": firstOnboarding(c.Agent.TaskID, c.RTC.UserID), "AgentConfig": agent}
	if o.Mode == "realtime" {
		delete(agent, "UserID")
		agent["UserId"] = c.Agent.UserID
		llm := map[string]any{"Provider": "openai", "Voice": o.Realtime.Voice, "Instructions": o.Role}
		if o.Realtime.Temperature != nil {
			llm["Temperature"] = *o.Realtime.Temperature
		}
		if len(o.Realtime.TurnDetection) > 0 {
			llm["TurnDetection"] = o.Realtime.TurnDetection
		}
		request["LLMConfig"] = llm
		return SafeOnboardingValue(request).(map[string]any), nil
	}
	asr := buildOnboardingASR(o.ASR)
	llm := buildOnboardingLLM(o.LLM)
	tts := buildOnboardingTTS(o.TTS)
	llm["SystemMessages"] = []string{o.Role}
	mergeOnboarding(asr, o.Advanced.ASR)
	mergeOnboarding(llm, o.Advanced.LLM)
	mergeOnboarding(tts, o.Advanced.TTS)
	f := o.Features
	if f.Vision || f.ImageQA {
		stream := 0
		if f.VisionSource == "screen" {
			stream = 1
		}
		vision, _ := llm["VisionConfig"].(map[string]any)
		if vision == nil {
			vision = map[string]any{}
		}
		vision["Enable"] = true
		if f.Vision {
			snap, _ := vision["SnapshotConfig"].(map[string]any)
			if snap == nil {
				snap = map[string]any{}
			}
			snap["StreamType"] = stream
			vision["SnapshotConfig"] = snap
		} else {
			delete(vision, "SnapshotConfig")
		}
		llm["VisionConfig"] = vision
	} else if vision, ok := llm["VisionConfig"].(map[string]any); ok {
		vision["Enable"] = false
	}
	if len(f.MCP) > 0 {
		servers := []map[string]any{}
		for _, s := range f.MCP {
			servers = append(servers, map[string]any{"Name": s.Name, "URL": s.URL, "InterestedTools": s.Tools})
		}
		llm["MCP"] = servers
	}
	if len(f.BusinessTools) > 0 {
		llm["Tools"] = f.BusinessTools
	}
	mode := 1
	if f.SubtitleMode != nil {
		mode = *f.SubtitleMode
	}
	interrupt := 0
	if !f.Interrupt {
		interrupt = 1
	}
	vc := map[string]any{"ASRConfig": asr, "LLMConfig": llm, "TTSConfig": tts, "InterruptMode": interrupt, "SubtitleConfig": map[string]any{"DisableRTSSubtitle": !f.Subtitles, "SubtitleMode": mode}}
	if o.Avatar.Enabled {
		vc["AvatarConfig"] = map[string]any{"Enabled": true, "Provider": "Akool", "ProviderParams": map[string]any{"AvatarId": o.Avatar.AvatarID}}
	}
	if f.WebSearch.Enabled {
		params, _ := json.Marshal(map[string]any{"bot_id": f.WebSearch.AgentID, "stream": true})
		vc["WebSearchAgentConfig"] = map[string]any{"Enable": true, "FunctionName": "WebSearch", "FunctionDescription": "Search current information.", "ParamsString": string(params)}
	}
	if len(f.BusinessTools) > 0 {
		vc["FunctionCallingConfig"] = map[string]any{"ServerMessageUrl": f.ToolHandlerURL}
	}
	request["Config"] = vc
	return SafeOnboardingValue(request).(map[string]any), nil
}

func (c *Config) OnboardingSpeechRequest(name string) (map[string]any, error) {
	name = strings.ToLower(name)
	if c.Onboarding == nil || name != "asr" && name != "tts" {
		return nil, onboardingInvalid("module", "choose ASR or TTS")
	}
	if err := c.Onboarding.validateModule(name); err != nil {
		return nil, err
	}
	if err := c.Onboarding.ValidateCredentials(); err != nil {
		return nil, err
	}
	m := *c.Onboarding.Module(name)
	var provider map[string]any
	if name == "tts" {
		provider = buildOnboardingTTS(m)
	} else {
		provider = buildOnboardingASR(m)
	}
	return SafeOnboardingValue(provider).(map[string]any), nil
}

func firstOnboarding(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
func mergeOnboarding(dst, src map[string]any) {
	for k, v := range src {
		if nested, ok := v.(map[string]any); ok {
			existing, _ := dst[k].(map[string]any)
			if existing == nil {
				existing = map[string]any{}
			}
			mergeOnboarding(existing, nested)
			dst[k] = existing
		} else {
			dst[k] = v
		}
	}
}

func buildOnboardingASR(m OnboardingModule) map[string]any {
	p := map[string]any{}
	provider := map[string]string{"seed": "BytePlus", "amazon": "Amazon", "google-v1": "Google", "google-v2": "GoogleV2", "gateway": "ai_gateway"}[m.Provider]
	switch m.Provider {
	case "seed":
		p = map[string]any{"Mode": "SeedASR", "Language": m.Language, "AppId": m.AppID, "ApiResourceId": "volc.bigasr.sauc.duration", "StreamMode": 0}
		if m.Version == "2.0" {
			p["ApiResourceId"] = "volc.seedasr.sauc.duration"
			p["StreamMode"] = 2
			p["enable_nonstream"] = true
		}
	case "amazon":
		p = map[string]any{"Region": m.Region}
		if m.Language != "" {
			p["Language"] = m.Language
		}
	case "google-v1":
		p = map[string]any{"Language": m.Language}
		if m.Model != "" {
			p["Model"] = m.Model
		}
	case "google-v2":
		p = map[string]any{"RecognizerPath": m.RecognizerPath}
		if m.Language != "" {
			p["LanguageCodes"] = []string{m.Language}
		}
		if m.Model != "" {
			p["Model"] = m.Model
		}
	}
	return map[string]any{"Provider": provider, "ProviderParams": p}
}

func buildOnboardingLLM(m OnboardingModule) map[string]any {
	switch m.Provider {
	case "modelark":
		return map[string]any{"Provider": "BytePlus", "EndPointId": m.EndpointID}
	case "openai":
		return map[string]any{"Provider": "OpenAI", "ModelName": m.Model, "Url": "https://api.openai.com/v1/chat/completions"}
	case "google":
		return map[string]any{"Provider": "Google", "ModelName": m.Model, "Url": "https://generativelanguage.googleapis.com/v1beta/models"}
	case "custom":
		return map[string]any{"Mode": "CustomLLM", "ModelName": m.Model, "Url": m.URL}
	case "bedrock":
		return map[string]any{"Provider": "Amazon", "ModelName": m.Model, "Region": m.Region}
	}
	return map[string]any{}
}

func buildOnboardingTTS(m OnboardingModule) map[string]any {
	p := map[string]any{}
	provider := map[string]string{"seed": "BytePlus", "amazon": "Amazon", "google": "Google", "openai": "OpenAI", "gateway": "ai_gateway", "elevenlabs": "Elevenlabs", "minimax": "minimax_bidirection"}[m.Provider]
	switch m.Provider {
	case "seed":
		resource, _ := m.SeedTTSResourceID()
		p = map[string]any{"app": map[string]any{"appid": m.AppID}, "audio": map[string]any{"voice_type": m.Voice}, "ResourceId": resource}
	case "openai":
		p = map[string]any{"URL": "https://api.openai.com/v1/audio/speech", "Model": m.Model, "Voice": m.Voice, "Speed": "1.0"}
	case "amazon":
		p = map[string]any{"Region": m.Region, "Language": m.Language, "VoiceID": m.Voice}
	case "google":
		p = map[string]any{"VoiceSelection": map[string]any{"LanguageCode": m.Language, "Name": m.Voice}}
	case "gateway":
		p = map[string]any{"Voice": m.Voice}
	case "elevenlabs":
		p = map[string]any{"VoiceID": m.Voice, "ModelID": m.Model, "URL": firstOnboarding(m.URL, "wss://api.elevenlabs.io/v1/text-to-speech")}
	case "minimax":
		p = map[string]any{"Model": m.Model, "VoiceID": m.Voice, "URL": firstOnboarding(m.URL, "wss://api.minimax.io/ws/v1/t2a_v2_bidi")}
	}
	return map[string]any{"Provider": provider, "ProviderParams": p}
}
