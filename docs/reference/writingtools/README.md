# WritingTools Reference Snippets

Extracted from [`theJayTea/WritingTools`](https://github.com/theJayTea/WritingTools) (GPL-3.0) strictly as behavioral reference while implementing **Grammar Manager** from scratch in pure Go:

| Reference File | Reusable Pattern | Target Go Package |
| --- | --- | --- |
| `clipboard_and_hotkey_patterns.py` | Hotkey debounce, clipboard backup/restore, `Ctrl+C` capture polling, `Ctrl+V` replacement | `internal/pipeline/pipeline.go`, `internal/win32/win32_windows.go` |
| `prompts_options.json` | Strict no-fluff system prompts + `ERROR_TEXT_INCOMPATIBLE_WITH_REQUEST` sentinel | `internal/config/config.go`, `internal/llm/router.go` |
| `autostart_windows.py` | Windows `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` autostart registry key | Phase 4 (`internal/win32/autostart_windows.go`) |