// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"convo-cli/internal/auth"
	"convo-cli/internal/errs"
	"convo-cli/internal/meta"
	"convo-cli/internal/openapi"
)

type resourceRecoveryTransport func(*http.Request) (*http.Response, error)

func (f resourceRecoveryTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestResourceQueryRecoveryDistinguishesAuthorizationAndNetwork(t *testing.T) {
	for _, tc := range []struct {
		name, kind, code string
		transport        resourceRecoveryTransport
	}{
		{"invalid refresh", "authorization", "byteplus-rtc.auth.token_exchange_failed", func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 400, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":"invalid_request","error_description":"The request parameter refresh_token is invalid."}`))}, nil
		}},
		{"DNS failure", "network", "byteplus-rtc.openapi.request_failed", func(_ *http.Request) (*http.Response, error) {
			return nil, &net.DNSError{Name: "signin.example.com", Err: "no such host"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, original := auth.RefreshToken(context.Background(), &http.Client{Transport: tc.transport}, "https://signin.example.com/token", auth.TokenSet{ClientID: "client", RefreshToken: "fixture"})
			if original == nil {
				t.Fatal("token failure was not reproduced")
			}
			result := voiceResourceError(agentResourceFailure(original, "speech application", "default"), "asr", false)
			typed, ok := errs.As(result)
			if !ok || typed.Code != tc.code || typed.Details["failure_kind"] != tc.kind {
				t.Fatalf("recovery category: %v", result)
			}
			guide := typed.Details["guidance"].(agentResourceGuide)
			if strings.Contains(strings.ToLower(guide.Action), "create") || strings.Contains(strings.ToLower(typed.Hint), "create") {
				t.Fatal("failed query directed the user to create a resource")
			}
			login := meta.BinName + " auth login --force --browser=open"
			if strings.Contains(typed.Hint, login) != (tc.kind == "authorization") {
				t.Fatalf("recovery action: %s", typed.Hint)
			}
			args, ok := typed.Details["retry_argv"].([]string)
			if !ok || !strings.Contains(strings.Join(args, " "), "agent resources --module asr") {
				t.Fatal("resource query retry omitted its module")
			}
		})
	}
}

func TestEmptyResourceQueryOffersResourceCreation(t *testing.T) {
	_, err := chooseAgentResource(bufio.NewReader(strings.NewReader("")), io.Discard, "speech application", "", nil, false)
	typed, ok := errs.As(err)
	if !ok || typed.Type != errs.TypeNotFound || !strings.Contains(strings.ToLower(typed.Hint), "create") {
		t.Fatalf("empty resource recovery: %v", err)
	}
}

func TestResourceQueryHTTPFailureKeepsServiceCategory(t *testing.T) {
	for _, tc := range []struct {
		status int
		kind   string
	}{{403, "access"}, {401, "authorization"}, {500, "service"}} {
		original := &openapi.APIError{Action: "ListApplications", HTTPStatus: tc.status, RequestID: "request"}
		typed, ok := errs.As(agentResourceFailure(original, "speech application", "default"))
		if !ok || typed.Details["failure_kind"] != tc.kind || typed.Details["http_status"] != tc.status || typed.Details["request_id"] != "request" {
			t.Fatalf("HTTP %d category: %v", tc.status, typed)
		}
		if strings.Contains(typed.Hint, "Restore network") || strings.Contains(strings.ToLower(typed.Hint), "create") {
			t.Fatalf("HTTP %d action: %s", tc.status, typed.Hint)
		}
	}
}
