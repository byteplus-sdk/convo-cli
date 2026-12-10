// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"convo-cli/internal/errs"
	"convo-cli/internal/meta"
	"convo-cli/internal/openapi"
	"convo-cli/internal/product"
)

type agentResourceGuide struct {
	Flag             string `json:"selection_flag"`
	DocumentationURL string `json:"documentation_url"`
	ConsoleURL       string `json:"console_url"`
	Action           string `json:"action"`
}

func agentResourceGuideFor(resource string) agentResourceGuide {
	switch resource {
	case "model service":
		return agentResourceGuide{
			Flag:             "--" + bytePlusModelEndpointFlag,
			DocumentationURL: "https://docs.byteplus.com/en/docs/modelark/online-inference-standard",
			ConsoleURL:       "https://ai.byteplus.com/ark/region:ap-southeast-1/endpoint",
			Action:           "Check the selected project and region; create a model service in Online inference and wait until it is ready.",
		}
	case "model API key":
		return agentResourceGuide{
			Flag:             "--" + bytePlusModelAPIKeyFlag,
			DocumentationURL: "https://docs.byteplus.com/en/docs/modelark/api-key",
			ConsoleURL:       "https://ai.byteplus.com/ark/region:ap-southeast-1/apiKey",
			Action:           "Open API keys in the selected ModelArk project and create a named API key with access to the chosen model service.",
		}
	default:
		return agentResourceGuide{
			Flag:             "--" + bytePlusSpeechAppFlag,
			DocumentationURL: "https://docs.byteplus.com/en/docs/byteplusvoice/Speech_Console_Guide#E4ysfjvI",
			ConsoleURL:       "https://console.byteplus.com/voice/app",
			Action:           "Open the Seed Speech application console, create an application, and activate ASR and TTS. App ID and Access Token are available after activation.",
		}
	}
}

func agentResourceFailure(err error, resource, project string) error {
	typed, _ := errs.As(mapOpenAPIError(err))
	guide := agentResourceGuideFor(resource)
	kind := "resource_query"
	var network net.Error
	var response *openapi.APIError
	hasResponse := errors.As(err, &response)
	if typed.Type == errs.TypeAuth && !errors.As(err, &network) {
		kind = "authorization"
		guide.DocumentationURL, guide.ConsoleURL = "", ""
		guide.Action = fmt.Sprintf("Reauthorize the current BytePlus account with `%s auth login --force --browser=open`, then retry this resource query.", meta.BinName)
		typed.Hint = guide.Action
	} else if hasResponse && (response.HTTPStatus == http.StatusForbidden || strings.HasPrefix(response.Code, "AccessDenied") || response.Code == "LackPolicy") {
		kind = "access"
		guide.Action = "Ask the account owner or IAM administrator for access to the selected resources, then retry this resource query."
		typed.Hint = guide.Action
	} else if hasResponse && response.HTTPStatus == http.StatusUnauthorized {
		kind = "authorization"
		guide.Action = fmt.Sprintf("Verify the current account credentials; for account login, run `%s auth login --force --browser=open`, then retry this resource query.", meta.BinName)
		typed.Hint = guide.Action
	} else if errors.As(err, &network) || !hasResponse && typed.Code == "byteplus-rtc.openapi.request_failed" {
		kind = "network"
		if typed.Type != errs.TypeIO {
			typed = errs.New("byteplus-rtc.openapi.request_failed", errs.TypeIO, "%s", typed.Message).WithCause(err).WithDetails(typed.Details)
		}
		guide.DocumentationURL, guide.ConsoleURL = "", ""
		guide.Action = "Restore network access to the BytePlus service, then retry this resource query."
		typed.Hint = guide.Action
	} else if hasResponse {
		kind = "service"
		guide.Action = "Check the BytePlus service response and retry this resource query."
		typed.Hint = guide.Action
	} else {
		guide.Action = "Check access to the selected project and resources, then retry this resource query."
		typed.Hint = strings.TrimSpace(typed.Hint + " " + guide.Action)
	}
	if guide.DocumentationURL != "" {
		typed.Hint += fmt.Sprintf(" Guide: %s Console: %s", guide.DocumentationURL, guide.ConsoleURL)
	}
	typed.Message = fmt.Sprintf("Could not query %s resources: %s", resource, typed.Message)
	if typed.Details == nil {
		typed.Details = map[string]any{}
	}
	typed.Details["resource"] = resource
	typed.Details["project"] = project
	typed.Details["region"] = product.Current().OpenAPIRegion
	typed.Details["discovery_status"] = "failed"
	typed.Details["failure_kind"] = kind
	typed.Details["guidance"] = guide
	if hasResponse {
		typed.Details["http_status"] = response.HTTPStatus
		typed.Details["service_error_code"] = response.Code
		typed.Details["request_id"] = response.RequestID
	}
	if kind == "authorization" {
		typed.Details["recovery_argv"] = []string{meta.BinName, "auth", "login", "--force", "--browser=open"}
	}
	return typed
}
