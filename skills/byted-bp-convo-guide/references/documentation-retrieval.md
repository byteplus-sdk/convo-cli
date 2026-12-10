# Documentation retrieval

Use the CLI documentation commands for current BytePlus RTC material:

```bash
convo-cli docs search "StartVoiceChat"
convo-cli docs fetch <document-id>
convo-cli docs list
```

Search first, then fetch the exact result. Use list for browsing the documentation tree. Attribute versioned API fields to the fetched official document and state uncertainty when the official page does not define a value.

The BytePlus build routes these commands to the fixed BytePlus RTC documentation service. Keep API versions, endpoints, console paths, and account assumptions aligned with the fetched BytePlus source.

Before selecting a new provider, model, voice, protocol version or advanced field, fetch the relevant current documentation. Record its URL and distinguish the documented API version, required credential fields and request schema from example model or voice names. Check model image and tool capabilities using the selected model's documentation and account access.

Use `agent resources --module asr` with the appropriate `asr`, `llm`, `tts` or `rtc` module for the selected provider's account-owned RTC, Seed application and ModelArk resources. `agent resources --module tts --voices` reads Seed system voices from the current official directory and returns `data.resource_sources.voices`; cloned voices use the account API. A failed directory read provides the current documentation URL for manual selection. Third-party model, region and voice choices come from the provider's documentation or console; confirm the user's actual access.

The installed CLI's adapters support specific API versions and fields. A documentation update can add catalog entries immediately through discovery, while new providers or protocol fields need a corresponding tested adapter. Report the unsupported field and current CLI version, and check for a compatible CLI update. Keep the user's saved choices when retrying.
