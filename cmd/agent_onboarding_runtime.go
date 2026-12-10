// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"encoding/json"
	"strings"

	"convo-cli/internal/config"
	"convo-cli/internal/errs"
)

func onboardingCredential(values map[string]string, field string) (string, error) {
	reference := values[field]
	if !config.IsOnboardingEnvReference(reference) {
		return "", errs.New("byteplus-rtc.agent.missing_config", errs.TypeValidation, "configure the %s credential in the voice configuration", field)
	}
	value, missing := config.ResolveEnv(reference)
	if len(missing) != 0 || strings.TrimSpace(value) == "" {
		return "", errs.New("byteplus-rtc.config.unresolved_env", errs.TypeValidation, "the local %s credential is unavailable", field).WithParam(field)
	}
	return value, nil
}

func onboardingResourceCredential(values map[string]string, field string, fetch func() (string, error)) (string, error) {
	if values[field] != "" {
		return onboardingCredential(values, field)
	}
	value, err := fetch()
	if err != nil {
		return "", mapOpenAPIError(err)
	}
	return value, nil
}

func hydrateOnboardingRuntime(ctx context.Context, cfg *config.Config, voice map[string]any) error {
	o := cfg.Onboarding
	if err := o.ValidateCredentials(); err != nil {
		return err
	}
	client := newBytePlusResourceClient(cfg)
	for _, kind := range []string{"asr", "llm", "tts"} {
		module := o.Module(kind)
		field := strings.ToUpper(kind) + "Config"
		target, ok := voice[field].(map[string]any)
		if !ok {
			return errs.New("byteplus-rtc.agent.missing_config", errs.TypeValidation, "%s is required", field)
		}
		params := target
		if kind != "llm" {
			params = providerObject(target, "ProviderParams")
		}
		set := func(field string) error {
			value, err := onboardingCredential(module.Credentials, field)
			if err != nil {
				return err
			}
			params[field] = value
			return nil
		}
		expected := map[string]string{"seed": "BytePlus", "amazon": "Amazon", "google-v1": "Google", "google-v2": "GoogleV2", "google": "Google", "openai": "OpenAI", "modelark": "BytePlus", "bedrock": "Amazon", "gateway": "ai_gateway", "elevenlabs": "Elevenlabs", "minimax": "minimax_bidirection"}[module.Provider]
		if module.Provider == "custom" {
			if target["Mode"] != "CustomLLM" {
				return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "LLM provider differs from the saved configuration")
			}
		} else if target["Provider"] != expected && !(kind == "tts" && module.Provider == "seed" && target["Provider"] == "byteplus_Bidirectional_streaming") {
			return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "%s provider differs from the saved configuration", field).WithHint("update the %s provider in the configuration", kind)
		}
		if err := validateOnboardingEndpoint(module, kind, target, params); err != nil {
			return err
		}
		switch module.Provider {
		case "seed":
			if module.AuthMode == "api-key" {
				value, err := onboardingCredential(module.Credentials, "ApiKey")
				if err != nil {
					return err
				}
				if kind == "asr" {
					delete(params, "AppId")
					delete(params, "AccessToken")
					params["ApiKey"] = value
				} else {
					params["app"] = map[string]any{"apikey": value}
				}
			} else {
				key := "AccessToken"
				if kind == "tts" && module.Credentials["token"] != "" {
					key = "token"
				}
				token, err := onboardingResourceCredential(module.Credentials, key, func() (string, error) {
					return client.GetSpeechAccessToken(ctx, module.AppID)
				})
				if err != nil {
					return err
				}
				if strings.TrimSpace(token) == "" {
					return errs.New("byteplus-rtc.agent.missing_config", errs.TypeValidation, "%s speech application returned no credential", kind)
				}
				if kind == "asr" {
					params["AppId"], params["AccessToken"] = module.AppID, token
				} else {
					params["app"] = map[string]any{"appid": module.AppID, "token": token}
				}
			}
		case "modelark":
			key, err := onboardingResourceCredential(module.Credentials, "APIKey", func() (string, error) {
				return client.GetModelRawAPIKey(ctx, module.APIKeyID, firstNonEmptyString(module.ResourceProject, "default"))
			})
			if err != nil {
				return err
			}
			if strings.TrimSpace(key) == "" {
				return errs.New("byteplus-rtc.agent.missing_config", errs.TypeValidation, "model key resource returned no credential")
			}
			if _, exists := params["EndPointId"]; !exists {
				params["EndPointId"] = module.EndpointID
			}
			if endpoint, ok := params["EndPointId"].(string); !ok || strings.TrimSpace(endpoint) == "" {
				return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "select a ModelArk endpoint").WithParam("Config.LLMConfig.EndPointId")
			}
			params["APIKey"] = key
		default:
			fields := map[string][]string{
				"amazon": {"ID", "Secret"}, "bedrock": {"AccessKeyId", "SecretAccessKey"},
				"google-v1": {"CredentialsJSON"}, "google-v2": {"CredentialsJSON"},
				"google": {"APIKey"}, "openai": {"APIKey"}, "custom": {"APIKey"},
				"gateway": {"APIKey"}, "elevenlabs": {"APIKey"}, "minimax": {"APIKey"},
			}[module.Provider]
			if kind == "tts" && module.Provider == "google" {
				fields = []string{"CredentialsJSON"}
			}
			if len(fields) == 0 {
				return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "unsupported saved %s provider", kind)
			}
			for _, field := range fields {
				if err := set(field); err != nil {
					return err
				}
				if field == "CredentialsJSON" && !json.Valid([]byte(params[field].(string))) {
					return errs.New("byteplus-rtc.agent.missing_config", errs.TypeValidation, "%s credential JSON is invalid", kind)
				}
			}
		}
	}
	if avatar, ok := voice["AvatarConfig"].(map[string]any); ok && avatar["Enabled"] == true {
		if avatar["Provider"] != "Akool" {
			return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "choose Akool for this avatar configuration")
		}
		params := providerObject(avatar, "ProviderParams")
		if params["AvatarId"] == nil {
			params["AvatarId"] = o.Avatar.AvatarID
		}
		if id, ok := params["AvatarId"].(string); !ok || strings.TrimSpace(id) == "" {
			return voiceConfigInvalid("avatar.avatar_id", "configure a streaming avatar ID")
		}
		key, err := onboardingCredential(o.Avatar.Credentials, "APIKey")
		if err != nil {
			return err
		}
		params["ApiKey"] = key
	}
	if search, ok := voice["WebSearchAgentConfig"].(map[string]any); ok && search["Enable"] == true {
		params := map[string]any{}
		if raw, exists := search["ParamsString"]; exists {
			text, ok := raw.(string)
			if !ok || json.Unmarshal([]byte(text), &params) != nil || params == nil {
				return voiceConfigInvalid("features.web_search", "enter valid search parameters")
			}
		}
		if params["bot_id"] == nil {
			params["bot_id"] = o.Features.WebSearch.AgentID
		}
		if id, ok := params["bot_id"].(string); !ok || strings.TrimSpace(id) == "" {
			return voiceConfigInvalid("features.web_search.agent_id", "configure an AskEcho Agent ID")
		}
		params["stream"] = true
		raw, err := json.Marshal(params)
		if err != nil {
			return errs.Wrap(err, "byteplus-rtc.openapi.invalid_request", "encode search parameters")
		}
		search["ParamsString"] = string(raw)
		for field, value := range map[string]string{"FunctionName": "WebSearch", "FunctionDescription": "Search current information."} {
			if search[field] == nil {
				search[field] = value
			}
		}
		key, err := onboardingCredential(o.Features.WebSearch.Credentials, "APIKey")
		if err != nil {
			return err
		}
		search["APIKey"] = key
	}
	if len(o.Features.BusinessTools) > 0 {
		callback := providerObject(voice, "FunctionCallingConfig")
		signature, err := onboardingCredential(o.Features.Credentials, "ServerMessageSignature")
		if err != nil {
			return err
		}
		callback["ServerMessageSignature"] = signature
	}
	return nil
}

func validateOnboardingEndpoint(module *config.OnboardingModule, kind string, target, params map[string]any) error {
	field, expected := "", ""
	if kind == "llm" {
		field = "Url"
		switch module.Provider {
		case "openai":
			expected = "https://api.openai.com/v1/chat/completions"
		case "google":
			expected = "https://generativelanguage.googleapis.com/v1beta/models"
		case "custom":
			expected = module.URL
		case "modelark", "bedrock":
			if target[field] != nil {
				return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "the selected model provider uses its configured resource endpoint")
			}
		}
	} else {
		field = "URL"
		switch module.Provider {
		case "gateway":
			expected = module.URL
		case "openai":
			expected = "https://api.openai.com/v1/audio/speech"
		case "elevenlabs":
			expected = firstNonEmptyString(module.URL, "wss://api.elevenlabs.io/v1/text-to-speech")
		case "minimax":
			expected = firstNonEmptyString(module.URL, "wss://api.minimax.io/ws/v1/t2a_v2_bidi")
		}
	}
	if expected != "" {
		if value, exists := params[field]; exists && value != expected {
			return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "%s endpoint differs from the saved configuration", strings.ToUpper(kind)).WithHint("update the %s endpoint in the configuration", kind)
		}
		params[field] = expected
	}
	return nil
}

func hydrateOnboardingAgent(cfg *config.Config, agent map[string]any) error {
	if cfg.Onboarding == nil {
		return nil
	}
	for field := range cfg.Onboarding.Advanced.Credentials {
		if field != "ServerMessageSignatureForRTS" {
			return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "unsupported callback credential field")
		}
		value, err := onboardingCredential(cfg.Onboarding.Advanced.Credentials, field)
		if err != nil {
			return err
		}
		if agent == nil {
			return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "AgentConfig is required for callbacks")
		}
		agent[field] = value
	}
	return nil
}
