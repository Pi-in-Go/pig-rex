# pig-rex Parity & Core Adoption Gaps

## Upstream Interactive Reference
- **Upstream:** Rex terminal multiplexer (`https://www.superlogical.com/rex/docs`; `pig-rex` is an original PiG integration, recorded in `piglets/pig-rex/PARITY.md` and `components/rex/package.json`).
- **Interactive UI:** Rex is a terminal multiplexer, not an AI coding harness, and `rex` is not installed on this machine. The `rex` extension is intentionally inert outside Rex (`REX_BLOCK` unset or `rex` absent from `PATH`). Therefore the interactive reference is **plain PiG** (`~/.local/bin/pig-0.9.0`).

## Surface Comparison (`pig-rex` vs plain PiG)

| Surface | Upstream (plain PiG) | Piglet (`pig-rex`) | Cause | Status |
| --- | --- | --- | --- | --- |
| Startup resource dump | Blank lines 9-12 (no skills/extensions listed) | Baseline showed `[Skills] pigpen-rex` and `[Extensions] builtin:piglet`; now suppressed by `quietStartup: header`, row 4 reads `Press ctrl+o to show full startup help.` (cursor `0,36`) | Shared core `quietStartup: header` keeps startup clean | Fixed (intended) |
| Startup What's New (first run) | Silent | Silent (records `pig-rex` version `0.1.0` in `pigletChangelogVersions`) | `release.changelog: ./CHANGELOG.md` + `startupChangelogMode: summary` | Fixed (verified) |
| Startup What's New (upgrade from `0.0.9`) | Shows PiG changelog | Shows framed `What's New` block: `Updated to v0.1.0 · 4 changes in 1 release` / `3 added · 1 fixed · Use /changelog for details.` | `release.changelog` baked into binary; `startupNoticeStyle: framed` + `startupChangelogMode: summary` | Fixed (verified) |
| Slash menu (`/`) | Classic 5-row list (`→` marker, `(1/27)`, cursor `1,30`) | Modern 10-row list with collapsed `✦ skill: 1 skill`, built-in icons + live `Model:`/`Thinking:` descriptions, `❯` marker, `█`/`│` scrollbar, no `[t]`/`[u]`/`[p]` tags | Shared core `autocompleteStyle: modern` + `autocompleteMaxVisible: 10` + `CoreSlashMenu`; bundled `pigpen-rex` skill | Fixed (verified) |
| Slash scroll (`/` + 3×Down) | Classic list scrolled to `thinking` `(4/27)` | Modern 10-row list scrolled to `❯ 🌳 tree` with scrollbar | Shared core modern autocomplete | Fixed (verified) |
| Slash filter (`/hot`) | `→ hotkeys` (cursor `4,35`) | `❯ ⌨ hotkeys     Show all keyboard shortcuts` | Modern autocomplete + `CoreSlashMenu` icons | Fixed (verified) |
| File mention (`@not`) | `→ notes.txt` (cursor `4,35`) | `❯ notes.txt` (cursor `4,35`) | Modern autocomplete marker `❯` | Intended |
| Plain text (`hello world`) | Identical (cursor `11,36`) | Identical (cursor `11,36`), only row 4 startup hint differs | `quietStartup: header` | Intended |
| Shell mode (`!echo hi`) | Identical (cursor `8,36`) | Identical (cursor `8,36`), only row 4 startup hint differs | `quietStartup: header` | Intended |
| Help (`/hotkeys`) | Standard PiG hotkeys table | Byte-for-byte ANSI identical (0 diff rows, cursor `0,36`) | Inert outside Rex; no custom keybindings | Match |
| Model turns (`turn_text`, `turn_shell`, `turn_read`, `turn_edit`) | Standard PiG `bash`, `read`, `edit` tool cards | Identical built-in `bash`, `read`, `edit` tool cards and footer | Inert outside Rex; full PiG tool surface retained | Match |

## Core Hooks Needed
None required for `pig-rex`. All shared core experiences work out of the box via `piglet.yaml`.
