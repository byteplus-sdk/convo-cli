// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package openapi

import (
	"context"
	"encoding/json"
	"net/http"

	"convo-cli/internal/errs"
)

type BytePlusClonedVoice struct {
	SpeakerID        string `json:"SpeakerID"`
	Alias            string `json:"Alias"`
	State            string `json:"State"`
	ModelTypeDetails []struct {
		ModelType  int    `json:"ModelType"`
		ResourceID string `json:"ResourceID"`
	} `json:"ModelTypeDetails"`
}

func (v BytePlusClonedVoice) Available(version string) bool {
	if version != "1.0" && version != "2.0" {
		return false
	}
	if v.State != "Success" && v.State != "Active" {
		return false
	}
	for _, model := range v.ModelTypeDetails {
		if model.ResourceID == "seed-icl-"+version || version == "1.0" && model.ResourceID == "volc.megatts.default" {
			return true
		}
	}
	return false
}

func (c BytePlusResourceClient) ListClonedVoices(ctx context.Context, project string) ([]BytePlusClonedVoice, error) {
	voices := []BytePlusClonedVoice{}
	token := ""
	seen := map[string]bool{}
	for page := 1; page <= 100; page++ {
		body := map[string]any{"ProjectName": project, "PageNumber": page, "PageSize": 100}
		if token != "" {
			body["NextToken"] = token
			body["MaxResults"] = 100
		}
		raw, _ := json.Marshal(body)
		var result struct {
			Statuses  []BytePlusClonedVoice `json:"Statuses"`
			NextToken string                `json:"NextToken"`
		}
		if err := c.Speech.InvokeResult(ctx, InvokeOptions{Action: "BatchListMegaTTSTrainStatus", Version: "2023-11-07", Method: http.MethodPost, Body: raw}, &result); err != nil {
			return nil, err
		}
		voices = append(voices, result.Statuses...)
		if result.NextToken == "" {
			return voices, nil
		}
		if result.NextToken != "" {
			if seen[result.NextToken] {
				return nil, errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "voice listing returned a repeated pagination token")
			}
			seen[result.NextToken] = true
		}
		token = result.NextToken
	}
	return nil, errs.New("byteplus-rtc.openapi.invalid_request", errs.TypeValidation, "voice listing exceeded 100 pages; use My Voices to select an existing Speaker ID")
}
