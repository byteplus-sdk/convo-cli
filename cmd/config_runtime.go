// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"encoding/json"
	"os"
	"sort"
	"strings"

	"convo-cli/internal/config"
	projectenv "convo-cli/internal/env"
	"convo-cli/internal/errs"
)

type runtimeConfiguration struct {
	Dir                string            `json:"dir"`
	Configured         bool              `json:"configured"`
	Configuration      any               `json:"configuration"`
	Request            map[string]any    `json:"request"`
	Summary            map[string]any    `json:"summary"`
	Ready              bool              `json:"ready"`
	SchemaReady        bool              `json:"schema_ready"`
	CredentialReady    bool              `json:"credential_ready"`
	MissingEnv         []string          `json:"missing_env"`
	MissingCredentials []string          `json:"missing_credentials"`
	CloudChecks        map[string]string `json:"cloud_checks"`
	Readiness          map[string]string `json:"readiness,omitempty"`
}

func makeRuntimeConfiguration(cfg *config.Config, dir string) runtimeConfiguration {
	result := runtimeConfiguration{Dir: dir, Configured: cfg.Onboarding != nil, Summary: map[string]any{}, MissingEnv: []string{}, MissingCredentials: []string{}, CloudChecks: map[string]string{}}
	local, _ := projectenv.Load(projectenv.Path(dir))
	resolved := *cfg
	missing := map[string]bool{}
	for _, value := range []*string{&resolved.RTC.AppID, &resolved.RTC.RoomID, &resolved.RTC.UserID, &resolved.Agent.UserID, &resolved.Agent.TargetUserID, &resolved.Agent.TaskID} {
		if config.IsOnboardingEnvReference(*value) {
			name := (*value)[2 : len(*value)-1]
			*value = voiceEnvValue(name, local)
			if strings.TrimSpace(*value) == "" {
				missing[name] = true
			}
		} else {
			var names []string
			*value, names = config.ResolveEnv(*value)
			for _, name := range names {
				missing[name] = true
			}
		}
	}
	result.Summary["rtc"] = firstNonEmptyString(cfg.RTC.AppName, resolved.RTC.AppID)
	if cfg.Onboarding == nil {
		return result
	}
	o := cfg.Onboarding
	public, _ := config.SafeOnboardingValue(o).(map[string]any)
	result.Configuration = public
	for _, name := range []string{"language", "mode", "asr", "llm", "tts", "role", "welcome", "avatar", "features", "advanced"} {
		result.Summary[name] = public[name]
	}
	if o.Mode == "realtime" {
		for _, name := range []string{"asr", "llm", "tts", "avatar", "features", "advanced"} {
			delete(result.Summary, name)
		}
		result.Summary["realtime"] = public["realtime"]
	} else if o.TTS.Provider == "seed" {
		if tts, ok := result.Summary["tts"].(map[string]any); ok {
			tts["voice_category"] = o.TTS.SeedVoiceCategory()
			if resource, err := o.TTS.SeedTTSResourceID(); err == nil {
				tts["resource_id"] = resource
			}
		}
	}
	credentials := map[string]map[string]bool{}
	credentialInvalid := false
	for name, values := range voiceCredentialGroups(o) {
		active := name != "realtime"
		if o.Mode == "realtime" {
			active = name == "realtime" || name == "advanced"
		}
		credentials[name] = map[string]bool{}
		for key, reference := range values {
			present := false
			if config.IsOnboardingEnvReference(reference) {
				envName := reference[2 : len(reference)-1]
				value := voiceEnvValue(envName, local)
				present = strings.TrimSpace(value) != ""
				if !present && active {
					missing[envName] = true
				}
				if present && active && key == "CredentialsJSON" && (name == "asr" || name == "tts") && !voiceCredentialsJSONValid(value) {
					credentialInvalid = true
					result.Readiness = map[string]string{"code": "byteplus-rtc.config.invalid_field", "field": "onboarding." + name + ".credentials.CredentialsJSON", "message": "import a valid Google credentials JSON object"}
				}
			}
			credentials[name][key] = present
		}
	}
	result.Summary["credentials"] = credentials
	for name := range missing {
		result.MissingEnv = append(result.MissingEnv, name)
	}
	sort.Strings(result.MissingEnv)
	if o.Mode != "realtime" {
		for _, name := range []string{"asr", "llm", "tts"} {
			module := o.Module(name)
			if module.Provider == "seed" && module.AuthMode == "application" && module.Credentials["AccessToken"] == "" && module.Credentials["token"] == "" {
				result.MissingCredentials = append(result.MissingCredentials, name+".AccessToken")
			}
			if module.Provider == "modelark" && module.Credentials["APIKey"] == "" {
				result.MissingCredentials = append(result.MissingCredentials, name+".APIKey")
			}
		}
		result.CloudChecks["llm"] = "not-checked"
		for _, name := range []string{"asr", "tts"} {
			status := "not-checked"
			if o.Module(name).AccessChecked {
				status = "passed"
			}
			result.CloudChecks[name] = status
		}
	} else {
		result.CloudChecks["realtime"] = "not-checked"
	}
	request, err := resolved.OnboardingRequest()
	result.SchemaReady = err == nil
	result.CredentialReady = !credentialInvalid && len(result.MissingEnv) == 0 && len(result.MissingCredentials) == 0
	result.Ready = result.SchemaReady && result.CredentialReady
	if result.Ready {
		result.Request = request
	}
	if typed, ok := errs.As(err); ok {
		result.Readiness = map[string]string{"code": typed.Code, "field": typed.Param, "message": typed.Message}
	}
	return result
}

func voiceEnvValue(name string, local map[string]string) string {
	if value, exists := os.LookupEnv(name); exists {
		return value
	}
	return local[name]
}

func voiceCredentialsJSONValid(value string) bool {
	var document map[string]any
	return json.Unmarshal([]byte(value), &document) == nil && document != nil
}

func voiceCredentialGroups(o *config.Onboarding) map[string]map[string]string {
	groups := map[string]map[string]string{"asr": o.ASR.Credentials, "llm": o.LLM.Credentials, "tts": o.TTS.Credentials, "realtime": o.Realtime.Credentials, "advanced": o.Advanced.Credentials}
	if o.Avatar.Enabled {
		groups["avatar"] = o.Avatar.Credentials
	}
	if o.Features.WebSearch.Enabled {
		groups["features.web_search"] = o.Features.WebSearch.Credentials
	}
	if len(o.Features.BusinessTools) > 0 {
		groups["features"] = o.Features.Credentials
	}
	return groups
}
