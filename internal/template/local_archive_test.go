// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package template

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalArchiveRequiresVerifiedContentAndPreservesDefaultSource(t *testing.T) {
	raw := archiveMap(t, "repo-local", remoteFixture())
	archive := filepath.Join(t.TempDir(), "demo.tar.gz")
	if err := os.WriteFile(archive, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	defaultSource := RemoteSource{Repository: "byteplus-sdk/RTC_AIGC_Demo", Commit: "default", SHA256: strings.Repeat("0", 64)}
	localSource := RemoteSource{Repository: "byteplus-sdk/RTC_AIGC_Demo", Commit: strings.Repeat("a", 40), SHA256: fmt.Sprintf("%x", sum)}
	tmpl := Template{Available: true, Remote: &defaultSource}
	cache := filepath.Join(t.TempDir(), "cache")
	files, err := Resolve(context.Background(), tmpl, nil, RemoteOptions{Source: &localSource, ArchivePath: archive, CacheDir: cache, DryRun: true})
	if err != nil || len(files) == 0 {
		t.Fatalf("local archive: files=%d err=%v", len(files), err)
	}
	if tmpl.Remote.Commit != "default" {
		t.Fatal("default source changed")
	}
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote cache")
	}
	localSource.SHA256 = strings.Repeat("0", 64)
	if _, err := Resolve(context.Background(), tmpl, nil, RemoteOptions{Source: &localSource, ArchivePath: archive, CacheDir: cache}); err == nil {
		t.Fatal("accepted an archive with a different checksum")
	}
}
