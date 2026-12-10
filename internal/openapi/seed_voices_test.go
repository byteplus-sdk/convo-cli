// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package openapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type seedVoiceTransport func(*http.Request) (*http.Response, error)

func (f seedVoiceTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClonedVoiceListingUsesReadOnlyAPIAndTrainingModels(t *testing.T) {
	client := NewClient(staticProvider{credential: Credential{AccessKeyID: "ak", SecretAccessKey: "sk"}})
	client.Service = BytePlusSpeechService
	calls := 0
	client.HTTP = &http.Client{Transport: seedVoiceTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Query().Get("Action") != "BatchListMegaTTSTrainStatus" || r.URL.Query().Get("Version") != "2023-11-07" || r.Method != "POST" {
			t.Fatalf("voice action=%s", r.URL)
		}
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil || body["ProjectName"] != "project" {
			t.Fatal("missing project scope")
		}
		response := `{"Result":{"Statuses":[{"SpeakerID":"S_one","Alias":"Guide","State":"Success","ResourceID":"seed-icl-2.0","DemoAudio":"not-returned","ModelTypeDetails":[{"ModelType":1,"ResourceID":"seed-icl-1.0"}]}],"NextToken":"second"}}`
		if calls == 2 {
			if body["NextToken"] != "second" {
				t.Fatal("pagination token missing")
			}
			response = `{"Result":{"Statuses":[{"SpeakerID":"S_two","Alias":"Guide","State":"Active","ModelTypeDetails":[{"ModelType":5,"ResourceID":"seed-icl-2.0"}]}]}}`
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}
	voices, err := (BytePlusResourceClient{Speech: client}).ListClonedVoices(context.Background(), "project")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(voices) != 2 || !voices[0].Available("1.0") || voices[0].Available("2.0") || !voices[1].Available("2.0") {
		t.Fatalf("training model selection=%#v", voices)
	}
	raw, _ := json.Marshal(voices)
	if strings.Contains(string(raw), "not-returned") {
		t.Fatal("voice listing exposed audio URLs")
	}
}

func TestClonedVoicePaginationStopsAtFullFinalPage(t *testing.T) {
	for _, pages := range []int{1, 100} {
		t.Run(fmt.Sprint(pages), func(t *testing.T) {
			client := NewClient(staticProvider{credential: Credential{AccessKeyID: "ak", SecretAccessKey: "sk"}})
			calls := 0
			client.HTTP = &http.Client{Transport: seedVoiceTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > pages {
					t.Fatal("voice listing continued after the final page")
				}
				voices := make([]BytePlusClonedVoice, 100)
				for i := range voices {
					voices[i].SpeakerID = fmt.Sprintf("S_%d_%d", calls, i)
				}
				next := ""
				if calls < pages {
					next = fmt.Sprint(calls)
				}
				raw, _ := json.Marshal(map[string]any{"Result": map[string]any{"Statuses": voices, "NextToken": next}})
				return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(raw)))}, nil
			})}
			voices, err := (BytePlusResourceClient{Speech: client}).ListClonedVoices(context.Background(), "project")
			if err != nil || calls != pages || len(voices) != pages*100 {
				t.Fatalf("final page: calls=%d voices=%d error=%v", calls, len(voices), err)
			}
		})
	}
}

func TestClonedVoiceAvailabilityUsesTrainingResource(t *testing.T) {
	for _, tc := range []struct {
		state, resource, version string
		modelType                int
		want                     bool
	}{
		{"Success", "seed-icl-2.0", "2.0", 99, true},
		{"Active", "seed-icl-1.0", "1.0", 99, true},
		{"Active", "volc.megatts.default", "1.0", 1, true},
		{"Success", "", "2.0", 5, false},
		{"Success", "seed-icl-1.0", "2.0", 5, false},
		{"Training", "seed-icl-2.0", "2.0", 5, false},
	} {
		var voice BytePlusClonedVoice
		raw := fmt.Sprintf(`{"State":%q,"ModelTypeDetails":[{"ModelType":%d,"ResourceID":%q}]}`, tc.state, tc.modelType, tc.resource)
		if err := json.Unmarshal([]byte(raw), &voice); err != nil {
			t.Fatal(err)
		}
		if voice.Available(tc.version) != tc.want {
			t.Fatalf("availability: %#v", tc)
		}
	}
}
