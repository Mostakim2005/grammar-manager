# Product Intent & Feature Map (`PRODUCT.md`)
Permanent source of truth for `Grammar Manager`, a lightweight (~10–15 MB idle RAM) Windows grammar and rewrite utility driven by a global hotkey, system tray, and on-demand `localhost` settings UI. *(Implementation code anchors live in `docs/ARCHITECTURE.md`.)*

## 1. Core Vision & User Experience Intent
* **What This App Does:** Highlight text in any Windows app, press a global hotkey, and get clean grammar-corrected or rewritten text replaced in place (or copied safely on blocklisted apps) using configurable OpenAI-compatible LLM profiles, while restoring the user's original clipboard.
* **How It Must Feel to Use:** Razor-thin, invisible until triggered, crisp Light/Dark localhost settings when needed, zero console windows, and fast reliable clipboard handling.

---

## 2. Active Features (v1)

### System-Wide Grammar Fix
* **User Intention:** Highlight text anywhere on Windows, trigger a global hotkey, replace it in place with LLM-corrected text (aborting auto-paste safely if window focus drifts during inference), and restore the original clipboard cleanly without wiping non-text clipboards.
* **Verified By:** `internal/pipeline/pipeline_test.go :: TestHandleTriggerDirectReplaceAndRestore`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerLLMErrorRestoresClipboard`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerDropsOverlappingTrigger`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerFocusDriftFallsBackToClipboard`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerNoSelectionPreservesNonTextClipboard`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerPasteErrorKeepsClipboardAndToasts`

### Tray Quick Controls & Localhost Settings UI
* **User Intention:** Pure-Go Windows system tray icon with instant toggles (enable/disable hotkeys, switch provider profile, switch active preset, toggle cursor-adjacent popup, toggle Direct Replace vs. Clipboard-Only, toggle Start with Windows) plus a token-authenticated button (`X-GM-Token` + API key redaction) to open the embedded TypeScript settings UI on `127.0.0.1`.
* **Verified By:** `internal/server/server_test.go :: TestSettingsServerConfigAndHealth`, `internal/server/server_test.go :: TestSettingsServerRejectsNonLoopbackHost`, `internal/server/server_test.go :: TestSettingsServerRejectsMissingToken`, `internal/server/server_test.go :: TestSettingsServerRejectsCrossSiteFetchHeader`, `internal/server/server_test.go :: TestSettingsServerRedactsAndPreservesAPIKeys`, `internal/server/server_test.go :: TestSettingsServerValidatesConfigPayload`, `internal/config/store_test.go :: TestStoreConcurrentReplaceAndUpdate`

### Multi-Provider Profiles & Fallback Router
* **User Intention:** Single OpenAI-compatible HTTP client supporting multiple named provider profiles (Gemini, Groq, OpenRouter, DeepSeek, local Ollama, CLIProxy) with `http`/`https` URL validation, cross-host redirect protection, and ordered automatic fallback on error or timeout.
* **Verified By:** `internal/llm/router_test.go :: TestRouterFallback`, `internal/llm/router_test.go :: TestRouterTestConnection`, `internal/llm/router_test.go :: TestRouterRejectsInvalidScheme`, `internal/llm/router_test.go :: TestRouterStaleActiveProviderFallsBack`, `internal/llm/router_test.go :: TestRouterBlocksCrossHostRedirect`

### Per-App Blocklist & Safe Clipboard-Only Fallback
* **User Intention:** Inspect the active foreground executable (e.g., `WindowsTerminal.exe`, `Code.exe`) and automatically fall back to Clipboard-Only + toast notification instead of simulating `Ctrl+V`.
* **Verified By:** `internal/config/config_test.go :: TestConfigRoundTripAndBlocklist`, `internal/config/config_test.go :: TestConfigNormalizeRestoresEmptyPresetsAndPort`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerBlocklistFallsBackToClipboardOnly`

### Start with Windows
* **User Intention:** Optional HKCU `Run` registration so the daemon launches at login, toggled from the tray or settings UI and reflected back into live config on startup (`internal/win32/autostart_windows.go :: SetAutostart`).

### Rewrite Presets, Tray Submenu & Cursor Selection Popup
* **User Intention:** Nine built-in rewrite modes (`Proofread`, `Rewrite`, `Friendly`, `Professional`, `Concise`, `Summarize`, `Key Points`, `Table`, `Custom`) manageable in the Settings UI, switchable from the Tray `Active Preset` submenu, and optionally selectable per-trigger via a native zero-CGO cursor/caret-anchored Win32 popup (`ShowPresetPopup` / `SelectPresetPopup`).
* **Verified By:** `internal/config/presets_test.go :: TestDefaultPresetsAreComplete`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerUsesActivePreset`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerSelectionPopupUsesChosenPreset`, `internal/pipeline/pipeline_test.go :: TestHandleTriggerSelectionPopupCancelRestoresClipboard`

---

## 3. Wishlist (Deferred Beyond v1)
* **Voice Dictation Cleanup Preset:** Dedicated preset/hotkey tuned for speech-to-text phonetic slips, repeated words, and punctuation.
* **Per-Preset Hotkey Binding:** Bind a distinct global hotkey to each rewrite preset without opening the tray.
* **Local History & Undo:** Local log of original -> corrected pairs searchable in the localhost UI.
* **Wails Floating Overlay:** Optional cursor-adjacent floating overlay with side-by-side diff view layered over the Go core.
