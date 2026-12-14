---
name: byted-bp-convo-guide
description: Guide, configure, run, deploy to BytePlus IGA Pages and diagnose BytePlus RTC conversational AI and VoiceChat projects. Use for BytePlus voice agents, StartVoiceChat, RTC_AIGC_Demo, convo-cli, ASR, LLM, TTS, room audio and related RTC documentation or errors.
version: "0.0.2-beta.1"
---

# BytePlus Conversational AI Guide

Guide the user in their language. Use English for CLI commands and technical identifiers. For execution, resolve the installed CLI path and verify its version once; use the user's supplied binary when evaluating a package. Attach this Skill's `name/version` as process-scoped `VE_SKILL_ID` metadata, omitting it from user-facing examples.

```bash
convo-cli version --format json
```

The module-scoped resource and runtime configuration flow requires 0.0.1 or later. Check the installed version and command help before execution. Earlier installations can use the [existing resource workflow](references/resource-setup.md#existing-resource-command). Install or update the public CLI when it is part of the authorized task.

## Route by intent

| Intent or stage | Reference |
| --- | --- |
| New project, existing configuration, interruption, startup or first call | [Quickstart](references/quickstart.md) |
| Publish the RTC Demo, deploy to IGA Pages or refresh a preview | [IGA Pages](references/iga-pages.md) |
| Provider fields, named resources, local credentials or account access | [Resource setup](references/resource-setup.md) |
| Seed voices, avatar, features, advanced settings, extensions or Realtime | [Onboarding options](references/onboarding-options.md) |
| Start, stop or signed VoiceChat API operations | [VoiceChat API](references/voicechat-api.md) |
| Join, greeting, recognition, response or audio failure | [Runtime diagnosis](references/runtime-diagnosis.md) |
| Current provider, model, voice, protocol or parameter facts | [Documentation retrieval](references/documentation-retrieval.md) |

## Guide the conversation

Confirm language, environment and the existing project or new absolute directory. Explain ASR as “understand the user”, LLM as “generate a response” and TTS as “make the AI speak”. Ask for each module's provider before its named resources or local credential references. Reuse answers and saved choices; offer Seed speech credential reuse when applicable. Continue through ASR → LLM → TTS → avatar → features → advanced, then RTC, summary and the first call. Realtime uses its independent route.

Use `init`, `config set`, `config show --runtime`, `config validate`, `agent resources`, `agent check` and `dev` as described in the references. The Agent owns the question order and conversational stage. Choose the next question from saved configuration, readiness results and unresolved user choices. After an interruption or edit, inspect configuration, return to the affected module and recheck its dependencies.

Carry the absolute project directory and authentication context across commands. Show named choices and the next action in the user's language. Fetch current documentation before selecting new providers, models, voices, protocols or advanced fields; verify image and tool capabilities against it. Keep commands and links within the BytePlus product surface.

Present the CLI runtime summary in the conversation: providers, named resources, role, welcome, voice, avatar, features and RTC application. Edit configuration through the Skill or the Demo's existing Configure controls, then compare the loaded request before calling. Complete the first call after an AI response and user-confirmed audible speech; an enabled avatar also needs video confirmation. Report the reached stage when that evidence is pending.

## Credentials and failures

Collect keys, tokens, credential JSON and signatures through local hidden input or protected local tooling. Values stay in `.env.local` or the process environment; configuration contains `${ENV_NAME}` references. Summaries show credential presence. Sanitize copied tool results and dialogue evidence.

For errors, inspect the returned code, field, details and hint, retain saved choices and resolve the affected configuration, account or service condition before retrying. Prepare required local input or browser authorization and resume after the user completes it. Use `convo-cli doctor` for read-only readiness checks and the matching reference for runtime failures.

Read every JSON result's `_notice`. Report relevant update or Skill notices after the active task; synchronize through the installed CLI's `skills sync` with the required authorization, then load the synchronized Skill. Respect `CONVO_CLI_NO_UPDATE_NOTIFIER=1` and `CONVO_CLI_NO_SKILLS_NOTIFIER=1` in managed automation.

## Sources

- [BytePlus RTC conversational AI overview](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1310537)
- [BytePlus RTC VoiceChat API](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1558163)
- [RTC_AIGC_Demo](https://github.com/byteplus-sdk/RTC_AIGC_Demo)
