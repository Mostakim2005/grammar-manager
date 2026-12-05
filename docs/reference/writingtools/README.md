# Reference Notes

Behavioural notes gathered while designing Grammar Manager. No third-party source
code is stored in this repository — only original prose describing the problems the
implementation had to solve.

| Problem | Where it is solved |
| --- | --- |
| Rapid repeated hotkey presses corrupt the clipboard | `internal/pipeline/pipeline.go` — mutex + 400 ms debounce |
| Hotkey modifiers still held when synthetic input is sent | `internal/win32/input_windows.go` — `WaitModifiersReleased` |
| Clipboard not yet populated when `Ctrl+C` returns | `internal/win32/clipboard_windows.go` — sequence-number polling |
| User's clipboard overwritten by the rewrite cycle | `internal/pipeline/pipeline.go` — snapshot and restore |
| Per-app safety for terminals and editors | `internal/config/config.go` — `IsBlocklisted` |
| Login-time launch without a service | `internal/win32/autostart_windows.go` — HKCU `Run` value |
| Rewrite modes with distinct instructions | `internal/config/config.go` — `DefaultPresets` |

See `docs/DECISIONS_AND_TRAPS.md` for the invariants each of these must preserve.
