// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import (
	"encoding/json"
	"io"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

func configFieldName(field reflect.StructField) string {
	name := strings.Split(field.Tag.Get("json"), ",")[0]
	if name == "" {
		name = strings.Split(field.Tag.Get("yaml"), ",")[0]
	}
	return name
}

func onboardingFieldPaths() []string {
	paths := []string{"onboarding"}
	var visit func(reflect.Type, string)
	visit = func(t reflect.Type, prefix string) {
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			path := prefix + "." + configFieldName(field)
			paths = append(paths, path)
			if field.Type.Kind() == reflect.Struct {
				visit(field.Type, path)
			}
		}
	}
	visit(reflect.TypeFor[Onboarding](), "onboarding")
	return paths
}

func (c *Config) getOnboardingField(path string) (string, error) {
	o := c.Onboarding
	if o == nil {
		o = NewOnboarding(c)
	}
	value := reflect.ValueOf(o).Elem()
	parts := strings.Split(strings.TrimPrefix(path, "onboarding."), ".")
	if path == "onboarding" {
		parts = nil
	}
	for _, part := range parts {
		for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
			if value.IsNil() {
				return "", unknownFieldErr(path)
			}
			value = value.Elem()
		}
		switch value.Kind() {
		case reflect.Struct:
			found := false
			for i := 0; i < value.NumField(); i++ {
				if configFieldName(value.Type().Field(i)) == part {
					value, found = value.Field(i), true
					break
				}
			}
			if !found {
				return "", unknownFieldErr(path)
			}
		case reflect.Map:
			value = value.MapIndex(reflect.ValueOf(part))
			if !value.IsValid() {
				return "", unknownFieldErr(path)
			}
		default:
			return "", unknownFieldErr(path)
		}
	}
	if value.Kind() == reflect.String {
		return value.String(), nil
	}
	if value.Kind() == reflect.Interface && !value.IsNil() && value.Elem().Kind() == reflect.String {
		return value.Elem().String(), nil
	}
	raw, err := json.Marshal(value.Interface())
	if err != nil {
		return "", onboardingInvalid(strings.TrimPrefix(path, "onboarding."), "configuration requires valid JSON values")
	}
	return string(raw), nil
}

func (c *Config) setOnboardingField(path, text string) error {
	o := c.Onboarding
	if o == nil {
		o = NewOnboarding(c)
	}
	raw, err := yaml.Marshal(o)
	if err != nil {
		return onboardingInvalid("", "could not copy voice configuration")
	}
	var next Onboarding
	if err := yaml.Unmarshal(raw, &next); err != nil {
		return onboardingInvalid("", "could not copy voice configuration")
	}
	parts := strings.Split(strings.TrimPrefix(path, "onboarding."), ".")
	if path == "onboarding" {
		parts = nil
	}
	provided := map[string]map[string]json.RawMessage{}
	if len(parts) == 0 || len(parts) == 1 && next.Module(parts[0]) != nil {
		var objects map[string]json.RawMessage
		if json.Unmarshal([]byte(text), &objects) == nil {
			for _, name := range []string{"asr", "llm", "tts", "realtime"} {
				body := objects[name]
				if len(parts) == 1 {
					if name != parts[0] {
						continue
					}
					body = json.RawMessage(text)
				}
				var fields map[string]json.RawMessage
				if json.Unmarshal(body, &fields) == nil {
					provided[name] = fields
				}
				var module struct {
					Provider *string `json:"provider"`
				}
				if json.Unmarshal(body, &module) == nil && module.Provider != nil && *module.Provider != next.Module(name).Provider {
					resetOnboardingModule(&next, name)
				}
			}
		}
	}
	if len(parts) == 2 && parts[1] == "provider" {
		if module := next.Module(parts[0]); module != nil && module.Provider != text {
			resetOnboardingModule(&next, parts[0])
		}
	}
	if err := assignConfigValue(reflect.ValueOf(&next).Elem(), parts, text, path); err != nil {
		return err
	}
	for _, name := range []string{"asr", "llm", "tts", "realtime"} {
		previous, module := o.Module(name), next.Module(name)
		invalidateOnboardingResources(previous, module, provided[name])
		if name == "tts" && module.Provider == "seed" && (module.Provider != previous.Provider || module.Version != previous.Version || module.Voice != previous.Voice || module.VoiceCategory != previous.VoiceCategory) && (module.ResourceID == "" || module.ResourceID == previous.ResourceID) {
			module.SyncSeedTTSResource()
		}
	}
	if err := next.ValidatePublic(); err != nil {
		return err
	}
	if c.Onboarding == nil {
		c.Onboarding = &next
	} else {
		*c.Onboarding = next
	}
	c.Features = Features{Subtitles: next.Features.Subtitles, Interrupt: next.Features.Interrupt, MCP: len(next.Features.MCP) > 0}
	return nil
}

func resetOnboardingModule(o *Onboarding, name string) {
	*o.Module(name) = OnboardingModule{}
	if name == "tts" {
		delete(o.Advanced.TTS, "ProviderParams")
		delete(o.Advanced.TTS, "Context")
	}
}

func invalidateOnboardingResources(previous, next *OnboardingModule, provided map[string]json.RawMessage) {
	clearMetadata := func(field string, value *string, fallback string) {
		for key, raw := range provided {
			if strings.EqualFold(key, field) && strings.TrimSpace(string(raw)) != "null" {
				return
			}
		}
		*value = fallback
	}
	clearCredentials := func(keys ...string) {
		for _, key := range keys {
			if next.Credentials[key] == previous.Credentials[key] {
				delete(next.Credentials, key)
			}
		}
	}
	if next.Provider == "seed" {
		if next.AuthMode != previous.AuthMode {
			clearMetadata("app_name", &next.AppName, "")
			clearCredentials("AccessToken", "token", "ApiKey", "APIKey")
		}
		if next.AppID != previous.AppID || next.ResourceProject != previous.ResourceProject {
			clearMetadata("app_name", &next.AppName, "")
			if next.AuthMode == "application" || previous.AuthMode == "application" {
				clearCredentials("AccessToken", "token")
			}
		}
	}
	if next.Provider == "modelark" {
		if next.APIKeyID != previous.APIKeyID || next.ResourceProject != previous.ResourceProject {
			clearMetadata("api_key_name", &next.APIKeyName, "")
			clearCredentials("APIKey")
		}
		if next.EndpointID != previous.EndpointID || next.ResourceProject != previous.ResourceProject {
			clearMetadata("endpoint_name", &next.EndpointName, "")
		}
	}
	if next.Voice != previous.Voice {
		clearMetadata("voice_name", &next.VoiceName, "")
		clearMetadata("voice_source", &next.VoiceSource, "manual")
	}
	if !reflect.DeepEqual(previous, next) {
		next.AccessChecked = false
	}
}

func assignConfigValue(target reflect.Value, parts []string, text, path string) error {
	if len(parts) == 0 && target.Kind() == reflect.Pointer && strings.TrimSpace(text) == "null" {
		target.SetZero()
		return nil
	}
	for target.Kind() == reflect.Pointer {
		if target.IsNil() {
			target.Set(reflect.New(target.Type().Elem()))
		}
		target = target.Elem()
	}
	if target.Kind() == reflect.Interface && len(parts) > 0 {
		var value reflect.Value
		if target.IsNil() {
			value = reflect.ValueOf(&map[string]any{}).Elem()
		} else {
			value = reflect.New(target.Elem().Type()).Elem()
			value.Set(target.Elem())
		}
		if err := assignConfigValue(value, parts, text, path); err != nil {
			return err
		}
		target.Set(value)
		return nil
	}
	if len(parts) > 0 {
		switch target.Kind() {
		case reflect.Struct:
			for i := 0; i < target.NumField(); i++ {
				if configFieldName(target.Type().Field(i)) == parts[0] {
					return assignConfigValue(target.Field(i), parts[1:], text, path)
				}
			}
		case reflect.Map:
			if target.IsNil() {
				target.Set(reflect.MakeMap(target.Type()))
			}
			key := reflect.ValueOf(parts[0])
			value := reflect.New(target.Type().Elem()).Elem()
			if existing := target.MapIndex(key); existing.IsValid() {
				value.Set(existing)
			}
			if err := assignConfigValue(value, parts[1:], text, path); err != nil {
				return err
			}
			target.SetMapIndex(key, value)
			return nil
		}
		return unknownFieldErr(path)
	}
	if target.Kind() == reflect.String {
		target.SetString(text)
		return nil
	}
	value := reflect.New(target.Type())
	if target.Kind() == reflect.Struct {
		value.Elem().Set(target)
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value.Interface()); err != nil {
		if target.Kind() == reflect.Interface && !strings.ContainsAny(text, "{[\"") {
			target.Set(reflect.ValueOf(text))
			return nil
		}
		return onboardingInvalid(strings.TrimPrefix(path, "onboarding."), "enter a valid JSON configuration value")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return onboardingInvalid(strings.TrimPrefix(path, "onboarding."), "enter a single JSON configuration value")
	}
	target.Set(value.Elem())
	return nil
}
