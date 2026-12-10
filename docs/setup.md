# Skill-guided voice-agent onboarding

The official [Skill](../skills/byted-bp-convo-guide/SKILL.md) guides the conversation through ASR, LLM, TTS, avatars, features and advanced settings. The CLI creates projects, saves configuration, discovers resources, validates requests and starts the Demo. Choices are stored in `byteplus-rtc.config.yaml`; credentials are local environment references.

## First project

Use convo-cli 0.0.1-rc.4 or later and its pinned Demo template. Retain the resolved CLI executable and absolute project directory:

```bash
convo-cli version --format json
convo-cli init /absolute/path/my-agent --scene voice-agent --platform web
cd /absolute/path/my-agent
convo-cli config show --runtime --format json
```

For an existing compatible project, enter its directory and inspect the saved configuration. Keep its project files, local credentials and provider selections.

The Agent confirms the conversation language and environment, then asks for one module's provider before its resources or credentials. ASR understands the user, LLM generates a response, and TTS makes the AI speak. Seed and ModelArk use named account resources; third-party models, regions and voices come from current provider documentation or the user's console. Continue with avatar, requested features and advanced settings, then RTC and the final summary. OpenAI Realtime uses an independent model configuration.

## Configuration and runtime inspection

From the project directory, save one field at a time. Arrays and objects use quoted JSON; credential fields accept environment references:

```bash
convo-cli config set onboarding.asr.provider seed --format json
convo-cli config set onboarding.asr.version 2.0 --format json
convo-cli config set onboarding.asr.auth_mode api-key --format json
convo-cli config set onboarding.asr.language en-US --format json
convo-cli config set onboarding.asr.credentials.ApiKey '${ASR_KEY}' --format json
convo-cli config show --runtime --format json
```

Configure the actual key through protected local tooling in `.env.local` or the process environment. Keep credential values out of chat, command arguments, shell history and copied tool results. The saved field casing matches the provider contract.

`config show --runtime` is read-only. `data.configured` reports whether saved onboarding configuration exists. `data.configuration`, `summary` and `request` are sanitized. `schema_ready` describes request validity; `credential_ready` describes required local credential presence; `ready` combines them. Inspect `missing_env`, `missing_credentials`, `cloud_checks` and `readiness` (`code`, `field`, `message`) for unresolved configuration or access checks. Provider execution and audible speech need their own evidence.

The Agent keeps the conversational stage in its own context and chooses the next question from saved settings, missing fields and the user's answers. To resume or edit, inspect runtime configuration, return to the affected module in the conversation, save the revised field and inspect again. Recheck dependent voice, capability and feature settings after a provider change.

## Named resources

```bash
convo-cli agent resources --module asr --format json
convo-cli agent resources --module asr --write --format json
convo-cli agent resources --module tts --voices --format json
convo-cli agent resources --module rtc --format json
convo-cli config set rtc.app_id <selected-rtc-id> --format json
convo-cli config set rtc.app_name '<selected resource name>' --format json
convo-cli agent resources --module rtc --write --format json
```

The module option scopes discovery to the selected provider. Present resource names, disambiguate duplicates with IDs and save the chosen IDs through `config set`. Save `rtc.app_id` before the selected `rtc.app_name`; the CLI runtime summary uses that name. The RTC write obtains the matching key and writes local environment settings, using the GetToken fallback when applicable. Successful module writes return the same runtime configuration shape as `config show --runtime`. Other module writes verify selected resources and obtain their local credential references. Resource projects default to saved configuration; `--resource-project` explicitly overrides the project used by the operation. Seed voice results include source metadata.

The existing `agent resources --write` workflow remains available for established projects. Exact fields, local credential handling and account recovery are covered by [resource setup](../skills/byted-bp-convo-guide/references/resource-setup.md). Seed system and cloned voices, avatars, features, provider rates and Realtime are covered by [onboarding options](../skills/byted-bp-convo-guide/references/onboarding-options.md).

## Validation, startup and first call

After completing the requested configuration:

```bash
convo-cli config validate --format json
convo-cli agent check --format json
convo-cli config show --runtime --format json
convo-cli dev
```

Review provider names and resources, role, welcome, voice, avatar, features and RTC application with the user. Resolve configuration, local credential and service access errors before startup. Compare the Demo's loaded settings with the saved summary before calling.

Open the reported URL, allow microphone access, select Call now and say “Hello, can you hear me?” Confirm an AI response and audible speech; an enabled avatar also needs video confirmation. End the call and check cleanup. Use [runtime diagnosis](../skills/byted-bp-convo-guide/references/runtime-diagnosis.md) for the first missing stage.

## Local template verification

Supply `--template-archive`, `--template-commit` and `--template-sha256` together on `init`. The full commit and SHA-256 must match the archive's artifact manifest. Carry these values when retrying project creation and compare saved template provenance with the supplied source. Template pins are updated after the compatible Demo is merged into its master branch.

An archive check establishes source integrity. Verify project generation, local startup and cloud calls against that source. Local endpoint and process checks are described in [development and diagnostics](voice-agent.md#development-and-diagnostics).
