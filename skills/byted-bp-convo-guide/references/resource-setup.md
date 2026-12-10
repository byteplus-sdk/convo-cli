# Provider and resource setup

Follow [quickstart](quickstart.md) as one continuous conversation. At ASR, LLM and TTS ask for the provider before its resources or local credential references. Run configuration and resource commands from the absolute project directory and keep its authentication context.

## Named resources by module

`agent resources --module asr` discovers resources for the saved ASR provider; `llm`, `tts` and `rtc` select the other groups. Seed application mode queries speech applications, ModelArk queries model endpoints and API keys, and RTC queries applications. Read returned `id`, `name` and `display_name` values. Ask with names, use IDs for duplicates and preserve the mapping for summaries.

Choose the provider and its resource project before discovery. The operation defaults to that module's saved resource project; `--resource-project` explicitly overrides it for the operation. Keep third-party model, region and voice choices tied to current documentation or console access.

For a Seed application:

```bash
convo-cli config set onboarding.asr.provider seed --format json
convo-cli config set onboarding.asr.version 2.0 --format json
convo-cli config set onboarding.asr.auth_mode application --format json
convo-cli config set onboarding.asr.resource_project default --format json
convo-cli agent resources --module asr --format json
convo-cli config set onboarding.asr.app_id <selected-speech-id> --format json
convo-cli agent resources --module asr --write --format json
```

At LLM explain that a model service generates responses and its authorized key grants access:

```bash
convo-cli config set onboarding.llm.provider modelark --format json
convo-cli config set onboarding.llm.resource_project default --format json
convo-cli agent resources --module llm --format json
convo-cli config set onboarding.llm.endpoint_id <selected-model-id> --format json
convo-cli config set onboarding.llm.api_key_id <selected-key-id> --format json
convo-cli agent resources --module llm --write --format json
```

At RTC explain its call transport role:

```bash
convo-cli agent resources --module rtc --format json
convo-cli config set rtc.app_id <selected-rtc-id> --format json
convo-cli config set rtc.app_name '<selected resource name>' --format json
convo-cli agent resources --module rtc --write --format json
```

Save the selected RTC ID before its returned name. The name is shown in the CLI runtime summary presented by the Skill. A successful module write returns the same runtime configuration shape as `config show --runtime`, including the configuration, summary, request and readiness. The module write verifies selected resources and retrieves local environment references for their credentials. Matching `RTC_APP_ID` and `RTC_APP_KEY` can be reused. Browser projects use signed `GetToken` when AppKey access is denied or its lookup operation is unavailable. Verify browser preflight and actual RTC join, keeping tokens and keys out of copied results. Check Seed ASR and TTS service access separately with `agent check`; resource visibility and service activation have separate results.

## Provider fields

Use `config set <field> <value>`. Public module fields are below `onboarding.asr`, `onboarding.llm`, `onboarding.tts` or `onboarding.realtime`. Credential keys are below that module's `credentials` and are case-sensitive. Supply a literal `${ENV_NAME}` reference to a locally configured value.

| Module | Provider value | Public fields | Fields below `credentials` |
| --- | --- | --- | --- |
| ASR | `seed` | `version`, `auth_mode=application`, `app_id`, `resource_project`, `language` | Application access retrieves `AccessToken`; `auth_mode=api-key` uses `ApiKey`. |
| ASR | `amazon` | `region`; optional `language` | `ID`, `Secret` |
| ASR | `google-v1` | `language`; optional `model` | `CredentialsJSON` |
| ASR | `google-v2` | `recognizer_path`; optional `language` and `model` overrides | `CredentialsJSON` |
| ASR | `gateway` | `url` (`wss://`), `language` | `APIKey` |
| LLM | `modelark` | `resource_project`, `endpoint_id`, `api_key_id` | Resource access retrieves `APIKey`. |
| LLM | `openai` or `google` | `model` | `APIKey` |
| LLM | `custom` | `url` (`https://`), `model` | `APIKey` |
| LLM | `bedrock` | `region`, `model` (Bedrock model ID) | `AccessKeyId`, `SecretAccessKey` |
| TTS | `seed` | `version`, `auth_mode=application`, `app_id`, `resource_project`, `language`, `voice` | Application access retrieves `token`; `auth_mode=api-key` uses `ApiKey`. |
| TTS | `openai` | `model`, `voice` | `APIKey` |
| TTS | `amazon` | `region`, `language`, `voice` | `ID`, `Secret` |
| TTS | `google` | `language`, `voice` | `CredentialsJSON` |
| TTS | `gateway` | `url` (`wss://`), `voice` | `APIKey` |
| TTS | `elevenlabs` or `minimax` | `model`, `voice` (Voice ID); optional service `url` | `APIKey` |
| Realtime | `openai` | `voice`; `role` and `welcome` below `onboarding` | `APIKey` |

Seed ASR supports `en-US` and `zh-CN` under this contract. Confirm provider language, model, region and voice from current documentation; present actual defaults when reported and retain the user's selections. Seed TTS supports system and existing cloned voices with matching resource access. Verify voice availability through discovery, service checks and the first call.

## Local credentials and reuse

Prepare protected `.env.local` storage or a local secret-input operation and ask the user to complete credential input there. Save environment references through `config set`; values stay out of chat, API request arguments, shell history and copied logs. Use credential presence in summaries.

For an already configured Seed key:

```bash
convo-cli config set onboarding.asr.auth_mode api-key --format json
convo-cli config set onboarding.asr.credentials.ApiKey '${ASR_KEY}' --format json
```

For Amazon ASR, choose an available region; language is optional under the current contract:

```bash
convo-cli config set onboarding.asr.provider amazon --format json
convo-cli config set onboarding.asr.region <available-region> --format json
convo-cli config set onboarding.asr.credentials.ID '${ASR_AWS_ACCESS_KEY_ID}' --format json
convo-cli config set onboarding.asr.credentials.Secret '${ASR_AWS_SECRET_ACCESS_KEY}' --format json
```

For Google v2, choose the user's actual recognizer and any supported overrides:

```bash
convo-cli config set onboarding.asr.provider google-v2 --format json
convo-cli config set onboarding.asr.recognizer_path <recognizer-path> --format json
convo-cli config set onboarding.asr.credentials.CredentialsJSON '${ASR_GOOGLE_CREDENTIALS_JSON}' --format json
```

Parse Google credential files as JSON objects and serialize once to compact JSON for the environment value. Single-quote the dotenv value when the JSON contains no single quote, preserving quotes and JSON escapes. Reload in a clean process environment and run `agent check` from the project before startup. Report credential presence, JSON validity and cloud access separately.

The referenced variables must exist in the process environment or project `.env.local`. `config show --runtime` reports required local credential presence and readiness; `config validate` checks configuration. Account resource writes retrieve Seed/ModelArk credentials through authorization.

If both speech modules use Seed, offer reuse of the selected application or established API-key reference, then select the TTS version and voice. Copy an ASR `AccessToken` reference to TTS `token` for application mode, or reuse `ApiKey` for API-key mode. OpenAI LLM and TTS can reuse an established `APIKey` reference. Check permissions for each operation and inspect runtime configuration after changes.

## Query results and recovery

An empty candidate group means the query succeeded with no resources. An error leaves availability unresolved. Read the error code, field, details, hint and returned console guidance; retain successful selections and explain the affected module and next action. Retry discovery or the module write after the input or account/service condition changes.

For an invalid or expired Signin refresh token, run `convo-cli auth login --force --browser=open` in the project and have the user authorize the intended account. DNS, TLS and timeout errors need connection recovery. HTTP 401 indicates rejected credentials; HTTP 403 requires checking credentials and access. `AccessDenied.NoPermissionForApp` requires an accessible RTC application or access from its owner/IAM administrator. `ApplicationCredentials` HTTP 403 requires Seed application credential access from the account administrator.

After a failed configuration write or resource check, inspect `config show --runtime`, identify the affected field and return to that module in the conversation. Preserve valid choices and repair configuration, local references or service permissions before retrying. Resource creation follows a successful empty query. For the existing resource command, `data.discovery` reports `available`, `empty` or `failed` per group and speech errors can appear in `data.speech_error`.

| Resource | Guide and action |
| --- | --- |
| Model service | [ModelArk online inference](https://docs.byteplus.com/en/docs/modelark/online-inference-standard): create a service in the target project and wait until it is ready. |
| Model API key | [Obtain an API key](https://docs.byteplus.com/en/docs/modelark/api-key): create a named key with access to the selected service in that project. |
| Speech application | [Old Console Guide](https://docs.byteplus.com/en/docs/byteplusvoice/Speech_Console_Guide#E4ysfjvI): create an application in the [Seed Speech console](https://console.byteplus.com/voice/app), then activate the ASR and TTS services used by the setup. |
| RTC application | Open the RTC console linked by the CLI and create an application or request access to an existing one. |

Keep reported project, region and status filters. If a selected resource disappears, rediscover and ask for a replacement. For Seed connection failures, inspect module, endpoint, resource, HTTP status and sanitized cause. Compare saved configuration with the runtime request before attributing failure to service permissions. State the specific recovery action and retain the project for later resume.

## Account changes and permission failures

1. Keep the absolute project and authentication storage context. Stop its running dev process before switching accounts.
2. Privately check shell and `.env.local` credential ownership and update previous-account credentials locally. Shell variables take precedence. The server uses `BYTEPLUS_ACCESS_KEY_ID` and `BYTEPLUS_SECRET_ACCESS_KEY`; the CLI also supports them as an authentication fallback.
3. For Signin, run `convo-cli auth login --force --browser=open` and have the user authorize the intended account. For environment authentication, configure its access keys locally and verify resource discovery.
4. Rediscover affected modules with `agent resources --module asr`, using `llm`, `tts` or `rtc` as needed. Save chosen IDs and use the matching module write. Review account ownership and access for RTC and provider resources.
5. Recheck provider access, inspect the runtime summary and start with the selected RTC application. Compare the Demo's loaded configuration before calling.

`convo-cli dev --reconfigure` supports interactive RTC reselection. For the existing resource command, inspect `restart_required` and `next_steps` after a write. Reselecting the model key or speech application clears its previous local credential; the runtime obtains the selected resource's credential.

## Existing resource command

For a manual clone of the [Demo master branch](https://github.com/byteplus-sdk/RTC_AIGC_Demo/tree/master), or an established workflow using `agent resources`, the command remains available:

```bash
convo-cli agent resources --format json
convo-cli agent resources --write --app-id <selected-rtc-id> --resource-project <project> --model-endpoint-id <selected-model-id> --model-api-key-id <selected-key-id> --speech-app-id <selected-speech-id> --format json
convo-cli dev --app-id <selected-rtc-id>
```

Reuse explicit selections and ask for remaining choices at their module. The command's `data.choices` contains model endpoints, model API keys and speech applications. In noninteractive selection errors, `error.details.candidates` describes the current group and `error.details.choices` contains the discovered groups. Map the chosen name to its ID and retry.

For unresolved RTC discovery in this workflow, use the existing OpenAPI command:

```bash
convo-cli openapi invoke --action DescribeApps --version 2018-01-01 --method GET --query Offset=0 --query Limit=100 --query ProjectName=default --query UserName=vcloud --query Platform=0 --query Keyword= --format json
```

Capture the response privately; expose `AppId`, `Name` and activity status from `data.body.Result.AppList`. It can contain credentials. Accept `Status` or fallback `InstanceStatus` equal to `1` (number or string). Page with `Offset += 100` until a short page or a page with no new AppIDs, up to 100 pages; deduplicate AppIDs. The RTC `ProjectName=default` query is separate from the model/speech `--resource-project`.

In an interactive `agent resources --write` session, Flexible resources and the Realtime key can be configured independently. The Realtime hidden prompt stores `OPENAI_API_KEY`. Existing custom LLM projects use `CUSTOM_LLM_URL` and `CUSTOM_LLM_API_KEY`; the browser endpoint must match. OpenAI uses `OPENAI_API_KEY`, and Google LLM uses `GOOGLE_LLM_API_KEY`. Keep these values local.
