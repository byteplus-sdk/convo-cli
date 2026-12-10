// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"os"
	"strings"

	"convo-cli/internal/config"
	projectenv "convo-cli/internal/env"
	"convo-cli/internal/errs"
	"convo-cli/internal/openapi"
)

func queryVoiceModuleResources(ctx context.Context, client openapi.BytePlusResourceClient, m *config.OnboardingModule, speechLabel string) (map[string][]agentResourceOption, error) {
	project := firstNonEmptyString(m.ResourceProject, "default")
	if m.Provider == "seed" && m.AuthMode == "application" {
		apps, err := client.ListSpeechApps(ctx)
		if err != nil {
			return nil, agentResourceFailure(err, speechLabel, project)
		}
		return map[string][]agentResourceOption{"speech_apps": agentResourceChoices(nil, nil, apps, project)["speech_apps"]}, nil
	}
	if m.Provider == "modelark" {
		endpoints, err := client.ListModelEndpoints(ctx, project)
		if err != nil {
			return nil, agentResourceFailure(err, "model service", project)
		}
		keys, err := client.ListModelAPIKeys(ctx, project)
		if err != nil {
			return nil, agentResourceFailure(err, "model API key", project)
		}
		choices := agentResourceChoices(endpoints, keys, nil, project)
		delete(choices, "speech_apps")
		return choices, nil
	}
	return map[string][]agentResourceOption{}, nil
}

func checkVoiceModuleResources(ctx context.Context, cfg *config.Config, dir, name string, local map[string]string) error {
	m := cfg.Onboarding.Module(name)
	if m == nil || flagDryRun {
		return nil
	}
	if m.Provider == "seed" {
		m.AccessChecked = false
	}
	updates := map[string]string{}
	client := newBytePlusResourceClient(cfg)
	project := firstNonEmptyString(m.ResourceProject, "default")
	resources, err := queryVoiceModuleResources(ctx, client, m, name+" speech application")
	if err != nil {
		return err
	}
	if m.Provider == "seed" && m.AuthMode == "application" {
		choices := resources["speech_apps"]
		if _, err := chooseAgentResource(nil, nil, "speech application", m.AppID, choices, false); err != nil {
			return err
		}
		m.AppName = voiceResourceDisplayName(choices, m.AppID)
		token, err := client.GetSpeechAccessToken(ctx, m.AppID)
		if err != nil {
			return agentResourceFailure(err, name+" speech credentials", project)
		}
		if strings.TrimSpace(token) == "" {
			return errs.New("byteplus-rtc.agent.missing_config", errs.TypePrecondition, "the selected speech application has no access token")
		}
		key := "AccessToken"
		if name == "tts" {
			key = "token"
		}
		envName := strings.ToUpper(name) + "_BYTEPLUS_SEED_SPEECH_ACCESS_TOKEN"
		voiceCredentialMap(cfg.Onboarding, name)[key] = "${" + envName + "}"
		updates[envName] = token
	}
	if m.Provider == "modelark" {
		choices := resources
		if _, err := chooseAgentResource(nil, nil, "model service", m.EndpointID, choices["model_endpoints"], false); err != nil {
			return err
		}
		if _, err := chooseAgentResource(nil, nil, "model API key", m.APIKeyID, choices["model_api_keys"], false); err != nil {
			return err
		}
		m.EndpointName = voiceResourceDisplayName(choices["model_endpoints"], m.EndpointID)
		m.APIKeyName = voiceResourceDisplayName(choices["model_api_keys"], m.APIKeyID)
		key, err := client.GetModelRawAPIKey(ctx, m.APIKeyID, project)
		if err != nil {
			return agentResourceFailure(err, "model API key", project)
		}
		if strings.TrimSpace(key) == "" {
			return errs.New("byteplus-rtc.agent.missing_config", errs.TypePrecondition, "the selected model API key resource has no key")
		}
		voiceCredentialMap(cfg.Onboarding, name)["APIKey"] = "${LLM_BYTEPLUS_MODEL_API_KEY}"
		updates["LLM_BYTEPLUS_MODEL_API_KEY"] = key
	}
	credential := func(key string) string {
		reference := m.Credentials[key]
		if !config.IsOnboardingEnvReference(reference) {
			return ""
		}
		envName := reference[2 : len(reference)-1]
		return firstNonEmptyString(updates[envName], os.Getenv(envName), local[envName])
	}
	for key, reference := range m.Credentials {
		if !config.IsOnboardingEnvReference(reference) {
			return voiceConfigInvalid(name+".credentials."+key, "credentials require environment references")
		}
		envName := reference[2 : len(reference)-1]
		value := credential(key)
		if value == "" {
			return errs.New("byteplus-rtc.config.unresolved_env", errs.TypeValidation, "configure %s in the project .env.local or local environment", envName).WithParam(name + ".credentials." + key)
		}
		if key == "CredentialsJSON" {
			if !voiceCredentialsJSONValid(value) {
				return voiceConfigInvalid(name+".credentials.CredentialsJSON", "import a valid credentials JSON object")
			}
		}
	}
	if len(updates) > 0 {
		if _, err := projectenv.Write(projectenv.Path(dir), updates); err != nil {
			return err
		}
		for key, value := range updates {
			local[key] = value
		}
	}
	if m.Provider == "seed" {
		if err := config.Save(cfg, config.Path(dir)); err != nil {
			return err
		}
		provider, err := cfg.OnboardingSpeechRequest(name)
		if err != nil {
			return err
		}
		params := provider["ProviderParams"].(map[string]any)
		if m.AuthMode == "api-key" {
			if name == "asr" {
				params["ApiKey"] = credential("ApiKey")
			} else {
				params["app"].(map[string]any)["apikey"] = credential("ApiKey")
			}
		} else {
			if name == "asr" {
				params["AccessToken"] = credential("AccessToken")
			} else {
				params["app"].(map[string]any)["token"] = firstNonEmptyString(credential("token"), credential("AccessToken"))
			}
		}
		if err := checkSpeechAccess(ctx, strings.ToUpper(name), provider); err != nil {
			return err
		}
		m.AccessChecked = true
	}
	return nil
}

func voiceResourceDisplayName(options []agentResourceOption, id string) string {
	option, _ := voiceResourceOption(agentResourceOptions(options), id)
	return option.DisplayName
}

func voiceResourceOption(options []agentResourceOption, id string) (agentResourceOption, bool) {
	for _, option := range options {
		if option.ID == id {
			return option, true
		}
	}
	return agentResourceOption{}, false
}

func voiceCredentialMap(o *config.Onboarding, name string) map[string]string {
	m := o.Module(name)
	if m.Credentials == nil {
		m.Credentials = map[string]string{}
	}
	return m.Credentials
}
