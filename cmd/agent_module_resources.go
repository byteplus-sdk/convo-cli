// Copyright (c) 2026 BytePlus Pte. Ltd.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"convo-cli/internal/config"
	projectenv "convo-cli/internal/env"
	"convo-cli/internal/errs"
	"convo-cli/internal/meta"
)

func runModuleResources(cmd *cobra.Command, module, project string, voices, write bool) error {
	if module == "" && voices {
		module = "tts"
	}
	if module != "asr" && module != "llm" && module != "tts" && module != "rtc" {
		return errs.New("byteplus-rtc.cli.invalid_flag", errs.TypeValidation, "choose --module asr, llm, tts or rtc").WithParam("--module")
	}
	if voices && (module != "tts" || write) {
		return errs.New("byteplus-rtc.cli.invalid_flag", errs.TypeValidation, "--voices lists Seed TTS voices; use --module tts without --write").WithParam("--voices")
	}
	cfg, path, err := config.LoadNearest(".")
	if err != nil {
		return err
	}
	dir := projectDir(path)
	if module != "rtc" {
		if cfg.Onboarding == nil || cfg.Onboarding.Module(module).Provider == "" {
			return voiceConfigInvalid(module+".provider", "select the provider in the project configuration").WithHint("run %s config set onboarding.%s.provider <provider>", meta.BinName, module)
		}
		if cmd.Flags().Changed(bytePlusProjectFlag) {
			if err := cfg.Set("onboarding."+module+".resource_project", project); err != nil {
				return err
			}
		}
	}
	if write {
		if flagDryRun {
			return out().Data(map[string]any{"module": module, "dry_run": true, "written": false})
		}
		local, err := projectenv.Load(projectenv.Path(dir))
		if err != nil {
			return err
		}
		if module == "rtc" {
			if err := associateVoiceRTC(cmd, cfg, local, dir); err != nil {
				return voiceResourceError(err, module, true, voiceResourceRetryOptions(cmd)...)
			}
		} else {
			if err := cfg.Onboarding.ValidateSection(module); err != nil {
				return err
			}
			if err := checkVoiceModuleResources(cmd.Context(), cfg, dir, module, local); err != nil {
				return voiceResourceError(err, module, true, voiceResourceRetryOptions(cmd)...)
			}
			if err := config.Save(cfg, path); err != nil {
				return err
			}
		}
		return out().Data(makeRuntimeConfiguration(cfg, dir))
	}
	result := map[string]any{"module": module}
	if voices {
		if cfg.Onboarding.TTS.Provider != "seed" {
			return voiceConfigInvalid("tts.provider", "select Seed to discover its voices")
		}
		options, err := voiceResourceOptions(cmd.Context(), cfg)
		if err != nil {
			return err
		}
		result["resources"] = map[string][]agentResourceOption{"voices": options}
		if cfg.Onboarding.TTS.SeedVoiceCategory() == "system" {
			result["resource_sources"] = map[string]any{"voices": map[string]string{"kind": "documentation", "url": seedSystemVoiceSource(cfg.Onboarding.TTS.Version), "queried_at": time.Now().UTC().Format(time.RFC3339)}}
		}
	} else {
		resources, err := listVoiceResources(cmd.Context(), cfg, module)
		if err != nil {
			return voiceResourceError(err, module, false, voiceResourceRetryOptions(cmd)...)
		}
		result["resources"] = resources
	}
	return out().Data(result)
}

func listVoiceResources(ctx context.Context, cfg *config.Config, module string) (map[string][]agentResourceOption, error) {
	if module == "rtc" {
		client, err := newDevConsoleClient(cfg)
		if err != nil {
			return nil, err
		}
		apps, err := queryDevApps(ctx, client)
		if err != nil {
			return nil, err
		}
		options := []agentResourceOption{}
		for _, app := range apps {
			options = append(options, agentResourceOption{ID: app.AppID, Name: app.Name})
		}
		return map[string][]agentResourceOption{"rtc_apps": agentResourceOptions(options)}, nil
	}
	return queryVoiceModuleResources(ctx, newBytePlusResourceClient(cfg), cfg.Onboarding.Module(module), "speech application")
}

func associateVoiceRTC(cmd *cobra.Command, cfg *config.Config, local map[string]string, dir string) error {
	appID, missing := config.ResolveEnv(cfg.RTC.AppID)
	if cmd.Flags().Changed("app-id") {
		appID, missing = flagValue(cmd, "app-id"), nil
		if err := cfg.Set("rtc.app_id", appID); err != nil {
			return err
		}
	}
	if len(missing) != 0 || appID == "" {
		return errs.New("byteplus-rtc.config.missing_field", errs.TypeValidation, "select an RTC application").WithParam("rtc.app_id").WithHint("use %s agent resources --module rtc, then config set rtc.app_id <id>", meta.BinName)
	}
	id, key, err := resourceRTCApplication(cmd.Context(), cfg, local, appID, cmd.InOrStdin(), nil, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	updates := map[string]string{"RTC_APP_ID": id, "VITE_RTC_APP_ID": id, "RTC_APP_KEY": key}
	if _, err := projectenv.Write(projectenv.Path(dir), updates); err != nil {
		return err
	}
	cfg.RTC.AppID = id
	return config.Save(cfg, config.Path(dir))
}

func voiceResourceError(err error, module string, write bool, options ...string) error {
	if typed, ok := errs.As(err); ok {
		if typed.Details == nil {
			typed.Details = map[string]any{}
		}
		args := []string{meta.BinName, "agent", "resources", "--module", module}
		if write {
			args = append(args, "--write")
		}
		if len(options) == 0 {
			if project, ok := typed.Details["project"].(string); ok && project != "" {
				options = []string{"--resource-project", project}
			}
		}
		args = append(args, options...)
		typed.Details["retry_argv"] = args
		return typed
	}
	return err
}

func voiceResourceRetryOptions(cmd *cobra.Command) []string {
	options := []string{}
	for _, flag := range []string{bytePlusProjectFlag, "app-id"} {
		if cmd.Flags().Changed(flag) {
			options = append(options, "--"+flag, flagValue(cmd, flag))
		}
	}
	return options
}
