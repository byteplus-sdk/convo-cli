// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"encoding/hex"

	"github.com/spf13/cobra"

	"convo-cli/internal/errs"
	"convo-cli/internal/template"
)

func addLocalTemplateFlags(cmd *cobra.Command) {
	cmd.Flags().String("template-archive", "", "use a local Demo archive with a recorded commit and SHA-256")
	cmd.Flags().String("template-commit", "", "full commit of the local Demo archive")
	cmd.Flags().String("template-sha256", "", "SHA-256 of the local Demo archive")
}

func localTemplateOptions(cmd *cobra.Command) (template.RemoteOptions, error) {
	opts := template.RemoteOptions{DryRun: flagDryRun}
	archive := flagValue(cmd, "template-archive")
	commit := flagValue(cmd, "template-commit")
	checksum := flagValue(cmd, "template-sha256")
	if archive == "" && commit == "" && checksum == "" {
		return opts, nil
	}
	decodedCommit, commitErr := hex.DecodeString(commit)
	decodedSHA, shaErr := hex.DecodeString(checksum)
	if archive == "" || commitErr != nil || len(decodedCommit) != 20 || shaErr != nil || len(decodedSHA) != 32 {
		return opts, errs.New("byteplus-rtc.cli.invalid_flag", errs.TypeValidation, "a local template requires --template-archive, a full --template-commit, and --template-sha256")
	}
	opts.ArchivePath = archive
	entry, ok := template.Find("voice-agent", "web")
	if !ok || entry.Remote == nil {
		return opts, errs.New("byteplus-rtc.template.not_found", errs.TypeValidation, "the selected template has no remote source")
	}
	opts.Source = &template.RemoteSource{Repository: entry.Remote.Repository, Commit: commit, SHA256: checksum}
	return opts, nil
}
