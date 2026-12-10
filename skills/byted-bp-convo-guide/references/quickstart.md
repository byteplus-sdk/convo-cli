# Quickstart

Carry project creation, authentication, provider selection and startup through one workflow. The Agent organizes the conversational stage; saved configuration and runtime readiness determine the next unresolved question. Retain the absolute project directory and the user's choices.

## First conversation and environment

Speak in the user's language. Confirm conversation language, an existing project or new folder, and the local environment. Reuse known answers. Explain the voice modules as “understand the user”, “generate a response” and “make the AI speak”, introducing each provider choice at its module.

```bash
convo-cli doctor cli --format json
```

For an existing compatible project, enter its absolute directory and inspect:

```bash
convo-cli config show --runtime --format json
```

Read `data.configured`, `configuration`, `summary`, `request`, `schema_ready`, `credential_ready`, `ready`, `missing_env`, `missing_credentials`, `cloud_checks` and `readiness`. `readiness` provides `code`, `field` and `message` for an unresolved configuration issue. Preserve existing providers, role, welcome, voice, features and credential references; confirm imported choices with the user. A readiness result describes its own configuration or credential check.

## Project creation

Create a project with 0.0.1-rc.4 or later and the pinned official Demo:

```bash
convo-cli init /absolute/path/my-agent --scene voice-agent --platform web
cd /absolute/path/my-agent
convo-cli config set onboarding.language en-US --format json
convo-cli config set onboarding.mode voice-chat --format json
```

The generated project's `package.json` specifies its Node/npm requirements; `dev` checks them before startup. Keep the working directory inside the project for configuration, resource and development commands. Existing compatible projects retain their application files and local configuration.

## Provider-by-provider configuration

1. Ask which provider to use for the current module and save it. Reuse a provider the user already selected.
2. Ask for that provider's unresolved settings. Query current account resources or the Seed voice directory; use current third-party documentation or the user's console for model, region and voice choices.
3. Present resource names and use IDs for duplicate names. Save exact returned IDs. Follow [resource setup](resource-setup.md) for credential casing, local references and module-scoped writes.
4. Inspect saved configuration and readiness, summarize the current module, then introduce the next module. Keep service access checks and actual call results as separate evidence.

For a Seed ASR application:

```bash
convo-cli config set onboarding.asr.provider seed --format json
convo-cli config set onboarding.asr.version 2.0 --format json
convo-cli config set onboarding.asr.auth_mode application --format json
convo-cli config set onboarding.asr.resource_project default --format json
convo-cli config set onboarding.asr.language en-US --format json
convo-cli agent resources --module asr --format json
convo-cli config set onboarding.asr.app_id <selected-speech-id> --format json
convo-cli agent resources --module asr --write --format json
```

Ask the speech application question after selecting the provider. At LLM choose its provider, model and authorized access, then review role and welcome. At TTS choose its provider; Seed needs system or existing cloned voice, TTS/ICL version and matching speech settings. ASR and TTS can reuse Seed credentials with separate service access checks. Read [Seed voice selection](onboarding-options.md#seed-system-and-existing-cloned-voices).

```bash
convo-cli config set onboarding.role 'You help customers choose a bicycle.' --format json
convo-cli config set onboarding.welcome 'Hello! What kind of cycling do you enjoy?' --format json
```

Verify selected model image and tool-calling capabilities from its documentation and account access before saving `onboarding.llm.vision` and `onboarding.llm.tool_calls`. Continue with avatar, requested features and advanced settings using [onboarding options](onboarding-options.md). Realtime has a [separate configuration](onboarding-options.md#openai-realtime).

## Authentication and project context

Check authentication when BytePlus resource discovery or RTC access needs it:

```bash
convo-cli auth status --format json
```

Inspect doctor's `cli.auth`, `data.authenticated`, `data.expired` and errors. `doctor cli` can report unreadable credentials as a warning; `auth status` exposes Signin storage and refresh failures. If doctor reports environment AK/SK fallback, retain that authentication method. Resource discovery verifies account API access.

When account login is required:

```bash
convo-cli auth login --browser=open
```

Prepare the authorization URL and ask the user to authorize the intended account. Reuse valid authorization across modules. Resolve storage errors with a writable credential directory and network errors with connectivity recovery. For account switches follow [account changes](resource-setup.md#account-changes-and-permission-failures).

Resolve `CONVO_CLI_HOME` to an absolute path and supply it on every invocation, including startup. For project-local storage, create or enter the project and run `convo-cli auth login --project-auth`; subsequent commands in that project and its subdirectories reuse `auth.project: true`.

## Edit, retry and resume

```bash
convo-cli config show --runtime --format json
convo-cli config set onboarding.tts.voice <selected-voice> --format json
convo-cli config validate --format json
```

Return to the affected module in the conversation. Inspect saved settings after errors, correct the indicated field or access condition and revalidate. Review voice, provider parameters, capabilities and features after a provider change. Resume from unresolved configuration and the user's confirmed choices after an interruption.

For resource or access errors, explain the affected service, account/project context and next action. Keep successful selections, use returned console guidance and retry after the input or service condition changes. Follow [resource errors](resource-setup.md#query-results-and-recovery). Use `--dry-run` when a configuration or project preview is requested and label the result as a preview.

## Summary, startup and first call

At RTC, explain that the application carries the call, query named applications with `agent resources --module rtc`, save `rtc.app_id` followed by `rtc.app_name` from the selected result, and resolve its matching credential or token path through `agent resources --module rtc --write`. The saved name is shown in the CLI runtime summary presented by the Skill. Review the runtime summary with ASR, LLM, TTS, resource names, role, welcome, voice, avatar, features and RTC. Offer edits.

```bash
convo-cli config validate --format json
convo-cli agent check --format json
convo-cli config show --runtime --format json
```

Validate configuration and local credential availability; Seed ASR/TTS service connections are checked separately. Confirm other providers with actual call results. For Realtime follow its browser preflight and call route.

When startup is authorized:

```bash
convo-cli dev
```

The managed development workflow installs missing dependencies and starts the API and web client. Report local readiness and URLs, then compare the Demo's loaded configuration with the saved summary.

Give the concrete user action: open the reported URL, allow microphone access, select Call now and say “Hello, can you hear me?” Include camera/screen permission or avatar video confirmation when required. Verify RTC join, agent startup, recognition, a response to that utterance and audible AI speech. Ask for user audio confirmation when it cannot be observed. End the call and verify cleanup. Use [runtime diagnosis](runtime-diagnosis.md) for the first missing stage and report pending evidence.

The BytePlus VoiceChat contract uses API Version `2025-05-01`. Resource association uses the IDs returned by named candidates.

## Template provenance for local acceptance

Pass `--template-archive`, `--template-commit` and `--template-sha256` together on `init`, including retries. Match the supplied full commit and SHA-256 to the archive manifest and inspect saved template provenance against that record. The default pin is updated after the compatible Demo is merged into its master branch.

An archive check establishes source integrity; project generation, startup and cloud calls have their own evidence. For manual use of a clone of the [Demo master branch](https://github.com/byteplus-sdk/RTC_AIGC_Demo/tree/master), use the [existing resource command](resource-setup.md#existing-resource-command).
