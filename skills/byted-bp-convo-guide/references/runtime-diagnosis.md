# Runtime diagnosis

Run `convo-cli doctor --format json` and preserve the returned error code and details.

Check the flow in order:

1. The browser joined with the expected AppID, room ID, user ID, and RTC token.
2. StartVoiceChat returned success and the agent joined the same room.
3. The welcome message played.
4. Microphone capture and upstream audio are active.
5. ASR is enabled for the selected speech resource and emits recognition results.
6. The LLM request completes.
7. TTS produces audio and the remote stream is subscribed and audible.
8. StopVoiceChat completes when the session ends.

Hearing the welcome message establishes startup and downstream audio for that greeting. A response to the user's test utterance establishes the conversation turn. If later turns receive no response, inspect microphone publication and ASR first. Use `convo-cli explain-error <code>` for known RTC and VoiceChat errors. Keep provider credentials out of copied diagnostics.

## Call completion evidence

Check the Demo's loaded providers, role, welcome, voice, avatar and feature switches against the saved `config show --runtime` summary. Identify each result by its reached stage: configuration, provider credentials, Seed service connection, local process readiness, RTC join, cloud response, user-confirmed audio/video, and stop. A returned `ready` value describes the check that produced it.

After the user says “Hello, can you hear me?”, confirm that the AI answered that utterance and that the user heard its speech. For an avatar, confirm the video too. When sound needs user confirmation, give the concrete action: open the reported URL, allow microphone access, select Call now, speak, and report what was heard. Resume verification after the answer.

For a requested dialogue evaluation, retain complete sanitized Agent messages, user inputs, CLI interactions and tool results per scenario. Record the installed CLI path/version, loaded Skill path/version, scenario ID and task ID. Label unit, simulated-service, real-local-process, real-cloud and user-confirmed media evidence. Locate a dialogue defect by its exact message and explain the effect on the next user action. Preserve the corrected rerun with its package identity.
