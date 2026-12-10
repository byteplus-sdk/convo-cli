// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import (
	"testing"

	"convo-cli/internal/errs"
)

func readyOnboardingWithEnv(t *testing.T) *Config {
	t.Helper()
	c := readyOnboarding()
	c.Onboarding.LLM.Credentials = map[string]string{"APIKey": "${LLM_KEY}"}
	for _, name := range []string{"ASR_KEY", "LLM_KEY", "TTS_KEY"} {
		t.Setenv(name, "test-key")
	}
	return c
}

func TestValidateOnboardingActiveCredentials(t *testing.T) {
	c := readyOnboardingWithEnv(t)
	if report := Validate(c); report.HasErrors() {
		t.Fatalf("ready configuration: %+v", report.Findings)
	}
	t.Setenv("ASR_KEY", "")
	report := Validate(c)
	typed, ok := errs.As(report.Err())
	if !ok || typed.Param != "onboarding.asr.credentials.ApiKey" || typed.Code != "byteplus-rtc.config.unresolved_env" {
		t.Fatalf("unavailable credentials: %+v", report.Findings)
	}
}

func TestValidateResourceChangeRequiresNewCredentials(t *testing.T) {
	for _, module := range []string{"asr", "tts", "llm"} {
		t.Run(module, func(t *testing.T) {
			c := readyOnboardingWithEnv(t)
			m := c.Onboarding.Module(module)
			field := "api_key_id"
			if module != "llm" {
				m.AuthMode, m.AppID = "application", "old-app"
				m.Credentials = map[string]string{"AccessToken": "${OLD_TOKEN}", "token": "${OLD_TOKEN}"}
				t.Setenv("OLD_TOKEN", "test-token")
				field = "app_id"
			}
			if report := Validate(c); report.HasErrors() {
				t.Fatalf("original resource: %+v", report.Findings)
			}
			if err := c.Set("onboarding."+module+"."+field, "new-resource"); err != nil {
				t.Fatal(err)
			}
			if report := Validate(c); !report.HasErrors() {
				t.Fatal("new resource accepted previous environment credentials")
			}
		})
	}
}

func TestValidateOnboardingGoogleCredentialsJSON(t *testing.T) {
	for _, value := range []string{"invalid", "null", "[]", `"text"`, `{"client_email":"test@example.com"}`} {
		t.Run(value, func(t *testing.T) {
			c := readyOnboardingWithEnv(t)
			c.Onboarding.ASR = OnboardingModule{Provider: "google-v1", Language: "en-US", Credentials: map[string]string{"CredentialsJSON": "${GOOGLE_JSON}"}}
			t.Setenv("GOOGLE_JSON", value)
			report := Validate(c)
			if report.HasErrors() != (value != `{"client_email":"test@example.com"}`) {
				t.Fatalf("Google credential validation: %+v", report.Findings)
			}
		})
	}
}

func TestValidateOnboardingRejectsInvalidProvider(t *testing.T) {
	c := readyOnboardingWithEnv(t)
	c.Onboarding.ASR.Provider = "unknown"
	report := Validate(c)
	if typed, ok := errs.As(report.Err()); !ok || typed.Code != "byteplus-rtc.config.invalid_field" || typed.Param != "onboarding.asr.provider" {
		t.Fatalf("invalid provider: %+v", report.Findings)
	}
}

func TestValidateRealtimeUsesActiveConfigurationAndCallback(t *testing.T) {
	c := readyOnboardingWithEnv(t)
	o := c.Onboarding
	o.Mode = "realtime"
	o.Realtime = OnboardingModule{Provider: "openai", Voice: "alloy", Credentials: map[string]string{"APIKey": "${REALTIME_KEY}"}}
	t.Setenv("REALTIME_KEY", "test-key")
	o.ASR.Provider = "unknown"
	o.Advanced.TTS = map[string]any{"Context": map[string]any{"TagParse": "invalid"}}
	o.Features.Vision = true
	o.LLM.Vision = false
	if report := Validate(c); report.HasErrors() {
		t.Fatalf("inactive voice configuration: %+v", report.Findings)
	}
	o.Advanced.Agent = map[string]any{"ServerMessageURLForRTS": "https://example.com/events"}
	if _, err := c.OnboardingRequest(); err == nil {
		t.Fatal("Realtime callback accepted missing signature")
	}
	o.Advanced.Credentials = map[string]string{"ServerMessageSignatureForRTS": "${CALLBACK_SIGNATURE}"}
	t.Setenv("CALLBACK_SIGNATURE", "")
	if report := Validate(c); !report.HasErrors() {
		t.Fatal("Realtime callback accepted unresolved signature")
	}
	t.Setenv("CALLBACK_SIGNATURE", "test-signature")
	if report := Validate(c); report.HasErrors() {
		t.Fatalf("Realtime callback: %+v", report.Findings)
	}
	request, err := c.OnboardingRequest()
	if err != nil || request["Config"] != nil || request["AgentConfig"].(map[string]any)["ServerMessageURLForRTS"] != "https://example.com/events" {
		t.Fatalf("Realtime request: %v", err)
	}
}
