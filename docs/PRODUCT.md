# Grammar Manager — Product Specification

## Vision & UX Feel
Grammar Manager is a razor-thin, invisible-until-needed Windows utility (~10-15 MB idle RAM). Highlight text anywhere, press a global hotkey, and get clean grammar-corrected text in place—while keeping full control over provider profiles, auto-paste behavior, and per-app safety right from the system tray or an on-demand `localhost` settings page.

---

## Active Features (v1)

### [FEATURE: System-Wide-Grammar-Fix] | Aliases: grammar fix, hotkey rewrite, direct replace, clipboard restore
> **1-Line Summary:** Highlight text in any Windows app, trigger a global hotkey, replace it in place with LLM-corrected text, and restore the original clipboard.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[TRAP: Modifier-Key-Release-Timing]`, `[TRAP: Clipboard-Rich-Format-Preservation]`, `[TRAP: Clipboard-Polling-Over-Fixed-Sleep]`, `[TRAP: Overlapping-Hotkey-Serialization]`
* **Verified By:** `go test ./internal/pipeline/...` *(Phase 1 mock `OSBridge` tests)*

### [FEATURE: Tray-Quick-Controls] | Aliases: system tray, tray toggles, quick settings, localhost UI
> **1-Line Summary:** Pure-Go Windows system tray icon with instant toggles (enable/disable hotkeys, switch active provider profile, toggle Direct Replace vs. Clipboard-Only) plus a button to open the embedded TypeScript settings UI on `localhost`.
* **Links:** `[SUBSYSTEM: Tray-And-Localhost-UI]`
* **Verified By:** `go test ./internal/server/...` *(Phase 2-3 HTTP API & tray state tests)*

### [FEATURE: Multi-Provider-Profiles] | Aliases: openai compatible, gemini, groq, openrouter, deepseek, ollama, fallback
> **1-Line Summary:** Single OpenAI-compatible HTTP client supporting multiple named provider profiles (cloud or local Ollama) with ordered automatic fallback on error or timeout.
* **Links:** `[SUBSYSTEM: LLM-Provider-Router]`, `[DECISION: Single-OpenAI-Compatible-Client]`
* **Verified By:** `internal/llm/router_test.go :: TestRouterFallback`

### [FEATURE: App-Blocklist-Per-App-Mode] | Aliases: app blocklist, foreground window, terminal safety, clipboard only fallback
> **1-Line Summary:** Inspects the active foreground executable (e.g., `WindowsTerminal.exe`, `Code.exe`) and automatically falls back to Clipboard-Only + toast notification instead of simulating `Ctrl+V`.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[SUBSYSTEM: Win32-Input-And-Window]`
* **Verified By:** `internal/config/config_test.go :: TestConfigRoundTripAndBlocklist`

---

## Wishlist (Deferred Beyond v1)

### [WISHLIST: Voice-Dictation-Cleanup-Preset] | Aliases: voice dictation, speech to text cleanup
> **1-Line Summary:** Dedicated preset/hotkey tuned to fix speech-to-text phonetic slips, repeated words, and missing punctuation without altering meaning.
* **Links:** `[FEATURE: System-Wide-Grammar-Fix]`

### [WISHLIST: Multiple-Tone-Presets] | Aliases: tone presets, formal, casual, concise
> **1-Line Summary:** Additional rewrite modes (Formal, Concise, Casual) triggerable via separate hotkeys or tray selection.
* **Links:** `[FEATURE: Tray-Quick-Controls]`

### [WISHLIST: Local-History-And-Undo] | Aliases: rewrite history, undo log, sqlite history
> **1-Line Summary:** Local log of original -> corrected pairs searchable in the localhost UI with one-click copy.
* **Links:** `[SUBSYSTEM: Tray-And-Localhost-UI]`

### [WISHLIST: Wails-Floating-Overlay] | Aliases: wails v3, floating bar, diff view
> **1-Line Summary:** Optional cursor-adjacent floating overlay with side-by-side diff view layered on top of the Go core if needed later.
* **Links:** `[DECISION: Pure-Go-Tray-Plus-Localhost-UI]`