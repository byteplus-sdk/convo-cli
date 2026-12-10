// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package config

import "fmt"

func validateOnboardingSpeechRate(value any, low, high float64, field string) error {
	n, ok := number(value)
	if !ok || n < low || n > high {
		return onboardingInvalid(field, fmt.Sprintf("enter a numeric speech rate from %g to %g", low, high))
	}
	return nil
}

func validateOnboardingTTSSpeed(provider string, value any) error {
	field := "advanced.tts.ProviderParams.Speed"
	switch provider {
	case "minimax":
		return validateOnboardingSpeechRate(value, 0.5, 2, field)
	case "elevenlabs":
		return validateOnboardingSpeechRate(value, 0.7, 1.2, field)
	case "openai":
		if value != "1.0" {
			return onboardingInvalid(field, "OpenAI TTS uses the string \"1.0\" for Speed in this RTC integration")
		}
		return nil
	default:
		return onboardingInvalid(field, "configure the selected provider's documented speech rate field")
	}
}

func validateOnboardingGoogleSpeechRate(provider string, value any) error {
	field := "advanced.tts.ProviderParams.StreamingAudioConfig"
	params, ok := value.(map[string]any)
	if !ok {
		return onboardingInvalid(field, "enter a StreamingAudioConfig object")
	}
	if len(params) > 0 && provider != "google" {
		return onboardingInvalid(field, "StreamingAudioConfig requires Google TTS")
	}
	if rate, exists := params["SpeakingRate"]; exists {
		return validateOnboardingSpeechRate(rate, 0.25, 2, field+".SpeakingRate")
	}
	return nil
}
