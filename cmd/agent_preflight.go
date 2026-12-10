// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"convo-cli/internal/config"
	"convo-cli/internal/errs"
	"convo-cli/internal/meta"
	"convo-cli/internal/openapi"
)

var speechPreflightHTTP = &http.Client{Timeout: 8 * time.Second}

func newAgentCheckCmd() *cobra.Command {
	var runtimeStdin bool
	cmd := &cobra.Command{Use: "check", Short: "Check selected agent configuration and speech service access", RunE: func(c *cobra.Command, _ []string) error {
		cfg, path, err := config.LoadNearest(".")
		if err != nil {
			return err
		}
		var req openapi.StartVoiceChatRequest
		resources, err := currentAgentResourceContract()
		if err != nil {
			return err
		}
		if runtimeStdin {
			if err := decodeRuntimeAgentRequest(c.InOrStdin(), &req); err != nil {
				return err
			}
		} else {
			cleanup, err := resources.PrepareStart(c.Context(), cfg, c, flagDryRun)
			if err != nil {
				return err
			}
			defer cleanup()
			req, err = buildStartRequest(cfg, projectDir(path))
			if err != nil {
				return err
			}
		}
		if flagDryRun {
			return out().Data(map[string]any{"dry_run": true, "checks": []string{"configuration", "speech_access"}})
		}
		if err := resources.PrepareRuntimeStart(c.Context(), cfg, &req, runtimeStartOptions{localScene: !runtimeStdin}); err != nil {
			return err
		}
		var voice map[string]any
		if err := json.Unmarshal(req.Config, &voice); err != nil {
			return errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "Config must be a JSON object")
		}
		for _, key := range []string{"ASRConfig", "LLMConfig", "TTSConfig"} {
			if value, ok := voice[key].(map[string]any); !ok || len(value) == 0 {
				return errs.New("byteplus-rtc.agent.missing_config", errs.TypeValidation, "%s is required", key)
			}
		}
		for _, kind := range []string{"ASR", "TTS"} {
			provider, _ := voice[kind+"Config"].(map[string]any)
			if provider["Provider"] != "BytePlus" && !(kind == "TTS" && provider["Provider"] == "byteplus_Bidirectional_streaming") {
				continue
			}
			if err := checkSpeechAccess(c.Context(), kind, provider); err != nil {
				return err
			}
		}
		return out().Data(map[string]any{"ready": true, "issues": []any{}})
	}}
	cmd.Flags().BoolVar(&runtimeStdin, "runtime-request-stdin", false, "read the selected StartVoiceChat configuration from stdin")
	if resources, err := currentAgentResourceContract(); err == nil {
		resources.ConfigureStart(cmd)
	}
	return cmd
}

func checkSpeechAccess(ctx context.Context, kind string, provider map[string]any) error {
	params, _ := provider["ProviderParams"].(map[string]any)
	var resource, appID, token, apiKey, path string
	credential, _ := params["Credential"].(map[string]any)
	apiKey, _ = credential["ApiKey"].(string)
	if kind == "ASR" {
		resource, _ = params["ApiResourceId"].(string)
		appID, _ = params["AppId"].(string)
		token, _ = params["AccessToken"].(string)
		if directKey, _ := params["ApiKey"].(string); directKey != "" {
			apiKey = directKey
		}
		path = "/api/v3/sauc/bigmodel"
		switch params["StreamMode"] {
		case 2, int64(2), float64(2), json.Number("2"):
			path += "_async"
		case 1, int64(1), float64(1), json.Number("1"):
			path += "_nostream"
		}
	} else {
		resource, _ = params["ResourceId"].(string)
		if resource == "" {
			resource, _ = params["resourceId"].(string)
		}
		app, _ := params["app"].(map[string]any)
		appID, _ = app["appid"].(string)
		token, _ = app["token"].(string)
		if directKey, _ := app["apikey"].(string); directKey != "" {
			apiKey = directKey
		}
		path = "/api/v3/tts/bidirection"
	}
	if resource == "" {
		return errs.New("byteplus-rtc.agent.missing_config", errs.TypeValidation, "%s resource ID is required", kind)
	}
	key := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		return errs.Wrap(err, "byteplus-rtc.cli.internal", "create speech check nonce")
	}
	nonce := base64.StdEncoding.EncodeToString(key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://voice.ap-southeast-1.bytepluses.com"+path, nil)
	if err != nil {
		return errs.Wrap(err, "byteplus-rtc.cli.internal", "create speech check request")
	}
	headers := map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": nonce, "X-Api-Resource-Id": resource}
	if apiKey != "" {
		headers["X-Api-Key"] = apiKey
	} else {
		headers["X-Api-App-Key"], headers["X-Api-Access-Key"] = appID, token
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := speechPreflightHTTP.Do(req)
	if err != nil {
		cause := err
		for errors.Unwrap(cause) != nil {
			cause = errors.Unwrap(cause)
		}
		reason := cause.Error()
		for _, header := range []string{"X-Api-Key", "X-Api-Access-Key", "Authorization"} {
			if value := req.Header.Get(header); value != "" {
				reason = strings.ReplaceAll(reason, value, "[REDACTED]")
			}
		}
		if len(reason) > 512 {
			reason = reason[:512]
		}
		stage := "connection"
		var dns *net.DNSError
		var network net.Error
		switch {
		case errors.As(err, &dns):
			stage = "dns"
		case errors.As(err, &network) && network.Timeout():
			stage = "timeout"
		case strings.Contains(strings.ToLower(fmt.Sprintf("%T", cause)), "tls"), strings.Contains(strings.ToLower(fmt.Sprintf("%T", cause)), "x509"):
			stage = "tls"
		}
		return errs.New("byteplus-rtc.openapi.request_failed", errs.TypeIO, "%s connection check failed: %s", kind, reason).
			WithCause(err).WithDetails(map[string]any{"module": kind, "endpoint": req.URL.String(), "resource_id": resource, "failure_kind": "network", "connection_stage": stage, "cause_type": fmt.Sprintf("%T", cause), "cause": reason}).
			WithHint("check %s network access to %s and retry the current module", kind, req.URL.Hostname())
	}
	defer res.Body.Close()
	digest := sha1.Sum([]byte(nonce + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if res.StatusCode == http.StatusSwitchingProtocols && strings.EqualFold(res.Header.Get("Upgrade"), "websocket") && res.Header.Get("Sec-WebSocket-Accept") == base64.StdEncoding.EncodeToString(digest[:]) {
		return nil
	}
	message := fmt.Sprintf("%s connection check returned HTTP %d", kind, res.StatusCode)
	failureKind := "service"
	if res.StatusCode == http.StatusForbidden {
		message = fmt.Sprintf("%s access denied for resource %s (HTTP 403)", kind, resource)
		failureKind = "access"
	} else if res.StatusCode == http.StatusUnauthorized {
		message = fmt.Sprintf("%s credentials were rejected (HTTP 401)", kind)
		failureKind = "authorization"
	} else if res.StatusCode == http.StatusSwitchingProtocols {
		message = fmt.Sprintf("%s WebSocket handshake was invalid", kind)
		failureKind = "protocol"
	}
	return errs.New("byteplus-rtc.openapi.request_failed", errs.TypeIO, "%s", message).
		WithDetails(map[string]any{"module": kind, "endpoint": req.URL.String(), "resource_id": resource, "http_status": res.StatusCode, "failure_kind": failureKind}).
		WithHint("verify the speech credentials and service activation for %s; retry `%s agent check` from the project directory", resource, meta.BinName)
}
