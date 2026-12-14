// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package template

import "convo-cli/internal/product"

const (
	bytePlusVoiceAgentRemoteCommit    = "5e1b5e434361c9808a19eb1ab8f5827f61407bea"
	bytePlusVoiceAgentCandidateSHA256 = "729cf88779f88d899f6a0b85a6e92d1dba7ad1722cc6475285b014d3441d8d83"
)

// The URL and checksum are variables so local/E2E tests can serve the exact
// candidate archive before its reviewed Demo commit is published to GitHub.
var (
	bytePlusVoiceAgentRemoteURL    string
	bytePlusVoiceAgentRemoteSHA256 = bytePlusVoiceAgentCandidateSHA256
)

type bytePlusRegistryProvider struct{}

func (bytePlusRegistryProvider) Templates() []Template {
	profile := product.Current()
	return []Template{{
		Scene:       "voice-agent",
		Platform:    "web",
		Title:       "BytePlus Voice AI demo (web)",
		Description: "Full RTC_AIGC_Demo with a React web app, companion server, resource-driven VoiceChat, and server-managed agent lifecycle.",
		SDK:         SDK{Name: profile.SDKName, Version: profile.SDKVersion},
		Available:   true,
		Default:     true,
		Remote: &RemoteSource{
			Repository: "byteplus-sdk/RTC_AIGC_Demo",
			URL:        bytePlusVoiceAgentRemoteURL,
			Commit:     bytePlusVoiceAgentRemoteCommit,
			SHA256:     bytePlusVoiceAgentRemoteSHA256,
		},
	}}
}

func init() { registerRegistryProvider(product.BytePlusID, bytePlusRegistryProvider{}) }
