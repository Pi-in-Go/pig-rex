# Changelog

## [0.1.0]

### Added
- Retrofit with pig-porter v4.0 instrumentation (`portmap.json`, `inventory.json`, proof suite, and `PARITY.md`) and context-aware cancellation.
- Fused `rex` Go extension (inert outside Rex; probes `rex whoami --autostart=false --json` asynchronously on session start) and bundled `pigpen-rex` skill.
- Shared PiG core startup UX defaults (`quietStartup: header`, `startupNoticeStyle: framed`, `startupChangelogMode: summary`, modern slash-command menu).

### Fixed
- Inject `rex_context` via `systemPromptOptions` sections and retry failed `rex whoami` probes on subsequent session start or after cooldown.
