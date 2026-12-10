# Onboarding options

Read this reference when the user reaches Seed voice selection, avatar, features, advanced settings, extension providers or Realtime. Keep the [quickstart](quickstart.md) workflow, absolute project directory and saved configuration. Introduce each option when the conversation reaches it, explain its effect and collect unresolved settings. Provider and voice choices are configured through the CLI. The Demo preserves advanced request fields on loading and editing; Configure retains the upstream vendor and voice lists.

## Seed system and existing cloned voices

At TTS, ask whether the user wants a system voice or an existing cloned voice. Continue in the user's language. Save `onboarding.tts.voice_category=system` or `cloned`, `onboarding.tts.version`, the voice ID in `onboarding.tts.voice`, and the name in `onboarding.tts.voice_name`. The saved `onboarding.tts.resource_id` follows the category and version.

| Voice category | Version | Synthesis resource |
| --- | --- | --- |
| System | 1.0 | `volc.service_type.1000009` |
| System | 2.0 | `seed-tts-2.0` |
| Existing clone | 1.0 | `seed-icl-1.0` |
| Existing clone | 2.0 | `seed-icl-2.0` |

List voices after selecting Seed and the version:

```bash
convo-cli config set onboarding.tts.provider seed --format json
convo-cli config set onboarding.tts.voice '' --format json
convo-cli config set onboarding.tts.voice_category cloned --format json
convo-cli config set onboarding.tts.version 2.0 --format json
convo-cli agent resources --module tts --voices --format json
```

`data.resources.voices` displays names, adding Speaker IDs for duplicate names. System voices are read from the current official [TTS 1.0](https://docs.byteplus.com/en/docs/byteplusvoice/voicelist) or [TTS 2.0](https://docs.byteplus.com/en/docs/byteplusvoice/tts-voice-list) directory on each query; `data.resource_sources.voices` identifies its URL and query time. Existing cloned voices are queried by resource project through the signed `BatchListMegaTTSTrainStatus` read API. It selects `Success` or `Active` voices with a matching `ModelTypeDetails.ResourceID`. Use the training resource for ICL version selection; the purchased slot's `ResourceID` is asset metadata. If the training resource is missing, confirm the version in My Voices and enter the Speaker ID manually.

For a chosen existing voice:

```bash
convo-cli config set onboarding.tts.voice_category cloned --format json
convo-cli config set onboarding.tts.version 2.0 --format json
convo-cli config set onboarding.tts.voice S_existing_speaker --format json
convo-cli config set onboarding.tts.voice_name 'My guide' --format json
convo-cli config set onboarding.tts.auth_mode api-key --format json
convo-cli config set onboarding.tts.credentials.ApiKey '${LOCAL_SEED_KEY}' --format json
convo-cli config show --runtime --format json
```

The application path uses the selected `onboarding.tts.app_id` and its token. The Seed API key path uses the local `onboarding.tts.credentials.ApiKey` reference. ASR and TTS may reuse credentials and each has its own service access check. If the system directory is unavailable, use the documentation URL in the error and enter the current voice ID and name manually. A published voice directory establishes catalog metadata; account purchase and synthesis access need the service check and actual call.

If the account query is unavailable, show its error and the console link from `error.details`. Ask the user to open [Voice Library → My Voices](https://console.byteplus.com/voice/new/experience/clone?projectName=default), choose an existing trained voice, and copy its Speaker ID, name and ICL version. Save `onboarding.tts.voice_source=manual` for this selection. The API listing records `account`; system choices record `documentation`. Keep this task focused on an existing voice.

Review the TTS summary and the Demo request: the Speaker ID is `Config.TTSConfig.ProviderParams.audio.voice_type`, the selected resource is `ResourceId`, and the module credentials remain server-owned. Configure voice category, version, ID and name through the Skill and CLI voice catalog. Confirm the synthesized response and audible voice during a cloud call. Service access checks and voice metadata precede that audio evidence.

For linked voice edits, update category, version and voice together. The JSON object merges into the saved TTS module and retains its other provider settings:

```bash
convo-cli config set onboarding.tts '{"voice_category":"cloned","version":"2.0","voice":"S_existing_speaker"}' --format json
```

Before discovering a different directory, save the previous TTS object locally, clear `onboarding.tts.voice`, choose the category and version, query voices, then set the new voice. If selection is cancelled, restore the saved object. Save the chosen or restored voice's name and source after its ID.

Sources: [VoiceChat fields](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1558163), [voice management API](https://docs.byteplus.com/en/docs/byteplusvoice/voicereplicationopenapi), [existing voice usage](https://docs.byteplus.com/en/docs/byteplusvoice/voicereplication), [streaming synthesis](https://docs.byteplus.com/en/docs/byteplusvoice/streaming_tts).

## Digital avatar

Avatar is off by default. Ask “Enable a digital avatar?” If enabled, choose Akool, collect its API key through local hidden input and ask for the Streaming Avatar ID. Save:

```bash
convo-cli config set onboarding.avatar.enabled true --format json
convo-cli config set onboarding.avatar.provider Akool --format json
convo-cli config set onboarding.avatar.avatar_id '<streaming-avatar-id>' --format json
convo-cli config set onboarding.avatar.credentials.APIKey '${LOCAL_AKOOL_KEY}' --format json
convo-cli config show --runtime --format json
```

The avatar provider value is `Akool`; voice module provider values are lower case. The saved credential field is `APIKey`; the runtime maps it to Akool's `ApiKey`. Use `onboarding.features.subtitle_mode=1` for Akool. Verify provider readiness, the CLI runtime summary and the avatar's video and speech during the first call. See [digital avatars](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1848567).

Confirm an enabled avatar, web search or callback after its local key or signature is available. Use `config show --runtime` to identify missing variables. Have the user configure them through local input, then recheck readiness; retain the saved provider and resource selections.

## Optional features

Subtitles and voice interruption default to on; vision, image questions, MCP, search and business tools default to off. Ask whether the user wants to configure optional features, then explain each requested feature at its step. Retain existing choices when editing a project.

| Feature | Saved fields | Check and next action |
| --- | --- | --- |
| Visual understanding | `onboarding.features.vision`, `onboarding.features.vision_source=camera` or `screen` | Verify `onboarding.llm.vision` against the selected model. Browser permission and publication must match the chosen source. The upstream Demo camera and screen controls are unavailable while MCP or web search is enabled. Ask a question about something visible in that stream. |
| Image questions | `onboarding.features.image_qa` | Verify `onboarding.llm.vision`. For an explicit API integration, supply an accessible image URL and a question through a custom application or the signed CLI invocation; check the model's response. |
| MCP or a knowledge service | `onboarding.features.mcp` array of `{name,url,tools}` | Use a ModelArk or compatible API model with tool calling. The HTTPS SSE service must be reachable by the cloud service. Check available tools, then save the allowed tool names. Knowledge access requires a service exposing the relevant knowledge tools. |
| Web search | `onboarding.features.web_search.enabled`, `onboarding.features.web_search.agent_id` | Configure `onboarding.features.web_search.credentials.APIKey` with a local AskEcho key reference through `config set`. Verify model tool calling and the search result during a call. |
| Subtitles | `onboarding.features.subtitles`; optional `onboarding.features.subtitle_mode` | CLI Web configuration accepts enabled modes `0`, `1` and `3`, with `1` as the default. Akool requires `1`. CLI validation rejects enabled mode `2`; a disabled setting can retain it. Modes `0` and `1` require active TTS; enable TTS or choose `3` when `onboarding.advanced.tts.AutoActive=false`. Verify rendering with the upstream Demo and its pinned Web SDK. |
| Voice interruption | `onboarding.features.interrupt` | Speak while the AI is talking and confirm playback responds to the configured interruption behavior. |

Camera and screen sharing request browser permissions when used. Explain why that input is needed at the point of permission. The Demo's configured stream, saved `vision_source` and generated snapshot stream must agree.

The [official subtitle contract](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1337284#b30890d9) supports mode `2` for native audio synchronization. It reads the eight-byte big-endian `round_id` and `subtitle_index` from `IAudioFrame.extraInfo` through `registerAudioFrameObserver` and `onRemoteUserAudioFrame`. Native synchronization requires this SDK metadata. CLI validation rejects enabled mode `2` for Web configuration; generic OpenAPI requests retain the official API contract. Demo rendering follows its upstream implementation.

Example MCP setup at the feature step:

```bash
convo-cli config set onboarding.features.mcp '[{"name":"Knowledge","url":"https://knowledge.example.com/sse","tools":["lookup"]}]' --format json
convo-cli config show --runtime --format json
```

Model capability fields `onboarding.llm.tool_calls` and `onboarding.llm.vision` are recorded confirmations. Verify them with the selected model's documentation and actual integration access. If the feature validator reports an incompatible provider or capability, explain the reported reason and return to the affected module to edit its configuration. Revalidate the combination and compare the CLI runtime summary. Use unique MCP and business function names; `WebSearch` is reserved when search is enabled.

For search:

```bash
convo-cli config set onboarding.features.web_search.enabled true --format json
convo-cli config set onboarding.features.web_search.agent_id '<askecho-agent-id>' --format json
convo-cli config set onboarding.features.web_search.credentials.APIKey '${ASKECHO_API_KEY}' --format json
convo-cli config show --runtime --format json
```

See [MCP](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1856160) and [web search](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1856161) for current protocol and service details. A validated saved combination needs a call using the selected model and tools to establish runtime behavior.

## Advanced settings

Offer advanced settings after optional features. Keep the defaults unless the user requests an adjustment. Explain each requested parameter's effect and use the exact API casing below. Save public values with `config set`; arrays and objects use quoted JSON. Load current [VoiceChat documentation](voicechat-api.md) for provider-specific nested fields and their supported ranges.

| Area | Allowed fields below `onboarding.advanced.<area>` | Guidance |
| --- | --- | --- |
| ASR | `VADConfig`, `VolumeGain`, `TurnDetectionMode`, `SeedASRParameters`, `ContextHistoryLength` | Configure semantic turn detection, silence handling, input gain and recognition context using the selected ASR contract. |
| LLM | `Temperature`, `TopP`, `MaxTokens`, `MaxCompletionTokens`, `HistoryLength`, `ThinkingType`, `ReasoningEffort`, `UserPrompts`, `VisionConfig` | Choose one positive integer output budget. History is a nonnegative integer. Thinking type accepts `enabled`, `disabled`, `auto`; effort accepts `minimal`, `low`, `medium`, `high`. Confirm model support. |
| TTS | `ProviderParams`, `IgnoreBracketText`, `Context`, `AutoActive` | Configure speech rate, emotion, voice parameters and broadcast filtering for the chosen TTS provider. Preserve its voice and service settings when merging `ProviderParams`. `AutoActive` is a boolean controlling TTS activation; subtitle modes `0` and `1` require `true`. |
| Agent | `ServerMessageURLForRTS`, `EnableConversationStateCallback`, `AnsMode` | The callback URL is HTTPS. Noise suppression accepts integer `0`–`3` under the current contract. |

For thinking, output budget and history:

```bash
convo-cli config set onboarding.advanced.llm.ReasoningEffort low --format json
convo-cli config set onboarding.advanced.llm.MaxCompletionTokens 4096 --format json
convo-cli config set onboarding.advanced.llm.HistoryLength 3 --format json
convo-cli config show --runtime --format json
```

`VisionConfig` covers video snapshot cadence and storage under the official nested schema. Verify the actual selected stream and storage access during a call. Configure the requested semantic turn detection or speech parameter only after confirming its provider supports it.

| Setting | Values and purpose |
| --- | --- |
| Semantic turn end | `onboarding.advanced.asr.VADConfig={"AIVAD":true,"SilenceTime":600}` enables semantic completion checks; silence is an integer from `500` to `2999` ms. `TurnDetectionMode=0` triggers a turn automatically; `1` gives the application control over triggering. |
| Bracket filtering | `onboarding.advanced.tts.IgnoreBracketText` is an integer array: `1` for `（）`, `2` for `()`, `3` for `【】`, `4` for `[]`, and `5` for `{}`. Use `[2,4]` for English parentheses and square brackets. Filtered text can still appear in subtitles. |
| Seed speech expression | `onboarding.advanced.tts.Context.TagParse=true` uses instruction tags generated by the model; `Context.QuoteUserQuestion` applies to Seed TTS 2.0. These context settings require Seed Speech. Confirm the chosen provider's emotion and speed fields from its API before configuring another TTS provider. |
| Video snapshots | `onboarding.advanced.llm.VisionConfig.SnapshotConfig` accepts `StreamType` (`0` camera, `1` screen), `Height` (`0`–`1792` pixels), `Interval` (`100`–`5000` ms), `ImagesLimit` (`0`–`50`) and `ImageDetail` (`high`, `low`, `auto`). Width follows the source aspect ratio. `Interval=1000` captures once per second. |
| Video storage | `VisionConfig.StorageConfig.Type=0` uses temporary server cache; `1` uses TOS and requires `TosConfig.AccountId` and `Bucket`, plus the selected storage region. Confirm the real bucket's access and captured images. |

These values follow [StartVoiceChat](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1558163). For Seed speech expressions, read [instruction tags](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-2139328). A local field check leaves the selected provider's runtime behavior to be verified.

Speech rate uses the selected TTS provider's RTC fields:

| TTS provider | Advanced field | Type and supported values |
| --- | --- | --- |
| MiniMax | `onboarding.advanced.tts.ProviderParams.Speed` | Number from `0.5` to `2`; `1.1` is valid. |
| ElevenLabs | `onboarding.advanced.tts.ProviderParams.Speed` | Number from `0.7` to `1.2`. |
| OpenAI | `onboarding.advanced.tts.ProviderParams.Speed` | String `"1.0"` under the current RTC integration; retain its default. |
| Google | `onboarding.advanced.tts.ProviderParams.StreamingAudioConfig.SpeakingRate` | Number from `0.25` to `2`. |
| Seed | `onboarding.advanced.tts.ProviderParams.audio.speech_rate` | Integer from `-50` to `100`; the selected voice and resource are retained. |

Use these paths with `config set`. Numeric provider rates use JSON numbers. `Context.TagParse` requires Seed Speech; `Context.QuoteUserQuestion` requires Seed TTS 2.0. To repair a saved incompatible configuration, clear `onboarding.advanced.tts.Context` with `{}` or remove `QuoteUserQuestion` from a version 1.0 Context object. Realtime uses its independent configuration.

After changing the TTS provider, review its voice, provider parameters and context against current documentation. Preserve valid common bracket filtering and TTS activation settings. For Seed version 1.0, retain supported `TagParse` and remove version 2.0's `QuoteUserQuestion`; inspect the runtime request after the edits.

After a failed `config set`, inspect its error field and `config show --runtime`. Return to the affected module in the conversation, correct the field and run `config validate` when the configuration is complete. Review saved choices before applying further changes.

Configure an RTS callback's signature locally before saving its URL:

```bash
convo-cli config set onboarding.advanced.credentials.ServerMessageSignatureForRTS '${LOCAL_RTS_SIGNATURE}' --format json
convo-cli config set onboarding.advanced.agent.ServerMessageURLForRTS https://callbacks.example.com/rtc --format json
convo-cli config show --runtime --format json
```

Saved public JSON must pass credential validation. Credential JSON and callback signatures belong to local environment references. Verify sanitized `data.request` for field propagation, then inspect actual callback or provider behavior for a runtime result.

Review advanced settings in the runtime summary with the user. Match selected values to the returned configuration and generated request. Credential summaries indicate presence; key and signature values stay local.

## Extension providers

Read [provider fields](resource-setup.md#provider-fields) for exact module paths and credential casing. These CLI provider paths are configured through the same provider-first flow:

| Provider | Inputs | Runtime evidence |
| --- | --- | --- |
| Amazon Bedrock LLM (`bedrock`) | `onboarding.llm.model`, `onboarding.llm.region`, `onboarding.llm.credentials.AccessKeyId`, `onboarding.llm.credentials.SecretAccessKey` environment references | Confirm account model access and a generated response in the chosen region. |
| ElevenLabs TTS (`elevenlabs`) | `onboarding.tts.model`, `onboarding.tts.voice`, `onboarding.tts.credentials.APIKey` environment reference; optional service URL | Confirm model/voice access and audible synthesis. |
| MiniMax TTS (`minimax`) | `onboarding.tts.model`, `onboarding.tts.voice`, `onboarding.tts.credentials.APIKey` environment reference; optional service URL | Confirm model/voice access and audible synthesis. |

Choose the model, region and voice from the provider's current documentation or console and confirm account access. The CLI retains existing selections and maps saved provider identifiers to runtime names. Capture the request mapping separately from live provider access and audible speech. For a requested integration that has pending credentials, access or runtime evidence, identify that concrete remaining action.

## Business tools and operations during a call

Business tools use a ModelArk model with tool calling, function definitions and an application-owned HTTPS service implementing the documented callback and tool-result protocol. Configure `onboarding.features.business_tools` with the function definitions, `onboarding.features.tool_handler_url` with the handler URL, and a local `onboarding.features.credentials.ServerMessageSignature` credential reference. Example:

```bash
convo-cli config set onboarding.features.credentials.ServerMessageSignature '${LOCAL_TOOL_SIGNATURE}' --format json
convo-cli config set onboarding.features.tool_handler_url https://tools.example.com/rtc --format json
convo-cli config set onboarding.features.business_tools '[{"type":"function","function":{"name":"check_order","description":"Read an order status","parameters":{"type":"object","properties":{"order_id":{"type":"string"}},"required":["order_id"]}}}]' --format json
convo-cli config show --runtime --format json
```

Verify the tool definition, the actual callback handler, signature verification, the returned result and the agent's response. A saved tool definition needs the handler service to complete a tool call. Preserve the user's authorization boundaries for the business action itself.

For explicitly requested Flexible call operations, integrate the documented `UpdateVoiceChat` API in a custom application or use the signed generic CLI invocation. See [VoiceChat API](voicechat-api.md#operations-on-an-active-call) for command fields and verify the observed effect. Browser controls follow the upstream Demo.

## OpenAI Realtime

Offer “Use an end-to-end model” for OpenAI Realtime. The Agent confirms language, environment and project, then configures Realtime, RTC and the final summary before startup. Save the OpenAI key reference, voice, role and welcome. After changing `onboarding.mode`, review existing choices under the selected mode.

```bash
convo-cli config set onboarding.mode realtime --format json
convo-cli config set onboarding.language en-US --format json
convo-cli config show --runtime --format json
```

Confirm language, environment and the project in the conversation, then save Realtime configuration:

```bash
convo-cli config set onboarding.realtime.provider openai --format json
convo-cli config set onboarding.realtime.voice alloy --format json
convo-cli config set onboarding.realtime.credentials.APIKey '${OPENAI_API_KEY}' --format json
convo-cli config set onboarding.role 'You are a helpful voice assistant.' --format json
convo-cli config set onboarding.welcome 'Hello! How can I help you?' --format json
convo-cli config show --runtime --format json
```

Optional `onboarding.realtime.temperature` accepts `0.6`–`1.2` under the current contract. Optional `onboarding.realtime.turn_detection` is JSON with `Type=server_vad`, `Threshold` between `0` and `1`, and nonnegative integer `PrefixPaddingMs` and `SilenceDurationMs`. Confirm current service support before changing these values.

At RTC select the named application, review the Realtime summary and start. Verify the Demo uses the Realtime configuration and its OpenAI credential; follow browser preflight, RTC join, an AI response and audible speech. Realtime has its own readiness path. Its startup or configuration result precedes the actual call evidence.

## Verification evidence

Record the reached stage from observable results: saved settings, validated fields, local credential presence, resource/service access, local startup, cloud response, user-confirmed audio/video. Preserve sanitized error codes and task IDs with their evidence. When an evaluation is requested, retain the full user-visible Agent messages, user inputs, CLI invocations, stdout/stderr and tool results per scenario, including the exact installed binary path, version and loaded Skill version. Report the utterance or prompt where a dialogue issue occurs and the subsequent recovery.
