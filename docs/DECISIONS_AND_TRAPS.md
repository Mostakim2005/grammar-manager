# Grammar Manager — Decisions & Traps

## Architectural Decisions

### [DECISION: Pure-Go-Tray-Plus-Localhost-UI] | Aliases: path a, no wails v1, zero cgo
> **1-Line Summary:** `[DECIDED BY: HUMAN]` Build v1 as a pure-Go zero-CGO Windows tray daemon with live tray toggles and an embedded TypeScript localhost settings UI instead of forking Python/PySide6 (`WritingTools`) or starting with Wails v3.
* **Links:** `[FEATURE: Tray-Quick-Controls]`, `[WISHLIST: Wails-Floating-Overlay]`
* **Rationale:** Keeps idle RAM at ~10-15 MB, produces a single fast-compiling Windows `.exe` in GitHub Actions without MinGW/CGO, and leaves the Go core cleanly decoupled if a Wails v3 overlay is ever added later.

### [DECISION: Single-OpenAI-Compatible-Client] | Aliases: openai api, multi provider
> **1-Line Summary:** `[DECIDED BY: HUMAN]` Use one OpenAI-compatible HTTP client with named provider profiles and fallback rather than separate per-vendor SDKs.
* **Links:** `[FEATURE: Multi-Provider-Profiles]`, `[SUBSYSTEM: LLM-Provider-Router]`
* **Rationale:** Gemini, Groq, OpenRouter, DeepSeek, and local Ollama all expose OpenAI-compatible `/chat/completions` endpoints.

---

## Engineering Traps

### [TRAP: Modifier-Key-Release-Timing] | Aliases: hotkey misfire, stuck ctrl, sendinput timing
> **1-Line Summary:** Simulating `Ctrl+C` while the user's fingers are still holding hotkey modifiers (`Ctrl`/`Alt`/`Shift`) causes Windows to misfire or type stray characters.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[SUBSYSTEM: Win32-Input-And-Window]`
* **Protected Code Anchors:** `internal/win32/win32.go :: OSBridge`
* **Rule:** Poll `GetAsyncKeyState` until modifier keys are released (with a short safety timeout of ~150ms) before dispatching `SendInput` for `Ctrl+C` or `Ctrl+V`.

### [TRAP: Clipboard-Rich-Format-Preservation] | Aliases: clipboard wipe, restore clipboard
> **1-Line Summary:** Overwriting the clipboard during `Ctrl+C` / `Ctrl+V` wipes the user's previously copied content unless snapshotted and restored after paste completes.
* **Links:** `[FEATURE: System-Wide-Grammar-Fix]`, `[FLOW: Hotkey-Clipboard-Pipeline]`
* **Protected Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`
* **Rule:** Snapshot `CF_UNICODETEXT` before simulating `Ctrl+C`, wait briefly (~120ms) after simulating `Ctrl+V` so the target app finishes reading the pasted text, and then restore the original clipboard content.

### [TRAP: Clipboard-Polling-Over-Fixed-Sleep] | Aliases: slow electron copy, clipboard race, sequence number
> **1-Line Summary:** Electron apps, browsers, and Word populate the Windows clipboard asynchronously after `Ctrl+C`; a fixed short sleep reads stale clipboard data.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[SUBSYSTEM: Win32-Input-And-Window]`
* **Protected Code Anchors:** `internal/win32/win32_windows.go :: WindowsBridge`
* **Rule:** Capture `GetClipboardSequenceNumber()` right before sending `Ctrl+C` and poll it every ~15ms (up to ~350ms) until it increments before reading `CF_UNICODETEXT`.

### [TRAP: Overlapping-Hotkey-Serialization] | Aliases: double trigger, clipboard mutex, hotkey debounce
> **1-Line Summary:** Rapidly pressing the global hotkey twice causes two concurrent `Ctrl+C` / restore sequences to race and corrupt the clipboard.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[FEATURE: System-Wide-Grammar-Fix]`
* **Protected Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`
* **Rule:** Guard the entire capture-LLM-paste cycle with a `sync.Mutex` and ignore triggers within a short debounce window (~400ms).