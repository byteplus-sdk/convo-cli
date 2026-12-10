# VoiceChat API

The CLI signs BytePlus RTC OpenAPI requests for region `ap-southeast-1`.

- Start: `Action=StartVoiceChat`, `Version=2025-05-01`
- Stop: `Action=StopVoiceChat`, `Version=2025-05-01`
- RTC room token: signed `GetToken`, `Version=2025-06-01`, when no local AppKey is supplied
- Update: `Action=UpdateVoiceChat`, `Version=2025-05-01`, through the signed `openapi invoke` path or a custom application integration

Use `convo-cli dev` for the managed project flow. Use lower-level commands only when the user needs to inspect or control an existing task. Preserve the field casing returned by BytePlus documentation and the CLI configuration schema.

## Operations on an active call

For an explicitly requested operation on an active Flexible task, send the documented `AppId`, `RoomId`, `TaskId`, `Command` and operation fields through a custom application or the signed CLI OpenAPI invocation. The registered `agent` lifecycle commands are `start`, `stop`, `status` and `check`.

The documented API operations use these command fields:

| Operation | Command | Operation fields |
| --- | --- | --- |
| Speak message | `ExternalTextToSpeech` | Nonempty `Message`, `InterruptMode=1` |
| Pause speech | `AudioCtrl` | `AudioConfig.Action=pause` |
| Resume speech | `AudioCtrl` | `AudioConfig.Action=play` |
| Add context | `ExternalPromptsForLLM` | Nonempty `Message` |
| Ask about picture | `ExternalTextToLLM` | Nonempty `Message`, `InterruptMode=1`, `ImageConfig` with `Action=insert`, integer `GroupID`, `ImageType=url` and an `Images` array of public HTTPS URLs; enable `onboarding.features.image_qa` in the CLI configuration. |

These fields describe API integrations. Check the current official `UpdateVoiceChat` documentation for the requested command's protocol and service support, and verify its observed effect during the call. For an explicitly requested integration or diagnostic operation, supply the documented JSON body through stdin:

```bash
convo-cli openapi invoke --action UpdateVoiceChat --version 2025-05-01 --method POST --body @- --format json
```

Carry the active call's `AppId`, `RoomId` and `TaskId`; inspect the returned API error and result. The [Function Calling guide](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1554654) documents `UpdateVoiceChat` for announcements and returning tool results, including the callback tool-call identity. Verify actual playback or model behavior after the API result.

Confirm evolving request fields against [the official VoiceChat API documentation](https://docs.byteplus.com/en/docs/byteplus-rtc/docs-1558163) through `convo-cli docs` before presenting them as current.
