// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"convo-cli/internal/config"
	"convo-cli/internal/errs"
	"convo-cli/internal/meta"
)

var seedVoiceCatalogHTTP = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var voiceHTML = regexp.MustCompile(`<[^>]+>`)
var voiceMarkdownEscape = regexp.MustCompile(`\\([[:punct:]])`)

func seedSystemVoiceSource(version string) string {
	code := "voicelist"
	if version == "2.0" {
		code = "tts-voice-list"
	}
	return "https://docs.byteplus.com/en/docs/byteplusvoice/" + code
}

var fetchSystemVoices = fetchSeedSystemVoices

func fetchSeedSystemVoices(ctx context.Context, version string) ([]config.SeedVoice, error) {
	source := seedSystemVoiceSource(version)
	query := url.Values{"LibraryCode": {"byteplusvoice"}, "DocumentCode": {source[strings.LastIndex(source, "/")+1:]}, "TimeBefore": {""}, "type": {"online"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.byteplus.com/api/doc/getDocDetail?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", meta.BinName+"/"+meta.Version)
	response, err := seedVoiceCatalogHTTP.Do(req)
	if err != nil {
		return nil, errs.Wrap(err, "byteplus-rtc.docs.request_failed", "read the current Seed voice directory")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errs.New("byteplus-rtc.docs.request_failed", errs.TypeIO, "Seed voice directory returned HTTP %d", response.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, 2<<20+1))
	if err != nil || len(raw) > 2<<20 {
		return nil, errs.New("byteplus-rtc.docs.request_failed", errs.TypeIO, "could not read the Seed voice directory")
	}
	var document struct {
		Result struct{ Content, MDContent string }
	}
	if json.Unmarshal(raw, &document) != nil {
		return nil, errs.New("byteplus-rtc.docs.request_failed", errs.TypeIO, "invalid Seed voice directory response")
	}
	content := document.Result.Content
	if content == "" || json.Valid([]byte(content)) {
		content = document.Result.MDContent
	}
	voices := parseSeedVoiceDirectory(content, version)
	if len(voices) == 0 {
		return nil, errs.New("byteplus-rtc.docs.request_failed", errs.TypeIO, "no voices could be read from the current Seed directory")
	}
	return voices, nil
}

func parseSeedVoiceDirectory(content, version string) []config.SeedVoice {
	voices := []config.SeedVoice{}
	seen := map[string]bool{}
	nameIndex, idIndex := -1, -1
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			nameIndex, idIndex = -1, -1
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i, cell := range cells {
			cell = voiceMarkdownEscape.ReplaceAllString(cell, "$1")
			cells[i] = strings.Join(strings.Fields(html.UnescapeString(voiceHTML.ReplaceAllString(cell, " "))), " ")
			cells[i] = strings.Trim(cells[i], " *`")
			switch strings.ToLower(cells[i]) {
			case "voice", "voice name", "name":
				nameIndex = i
			case "speaker id", "voice id", "voice type":
				idIndex = i
			}
		}
		if nameIndex < 0 || idIndex < 0 || nameIndex >= len(cells) || idIndex >= len(cells) {
			continue
		}
		id, name := cells[idIndex], cells[nameIndex]
		if id == "" || name == "" || strings.Trim(id, "-:") == "" || strings.ContainsAny(id, " \t<>`") || seen[id] {
			continue
		}
		seen[id] = true
		voices = append(voices, config.SeedVoice{ID: id, Name: name, Version: version})
	}
	return voices
}
