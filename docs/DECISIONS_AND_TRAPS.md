# Architectural Decisions, Waivers & Landmines (`DECISIONS_AND_TRAPS.md`)
Records locked architectural decisions, rejected options, licensing hygiene rules, and Win32/Go engineering traps for `Grammar Manager`. *(1-line trap pointers live in root `AGENTS.md`; implementation anchors live in `docs/ARCHITECTURE.md`.)*

## 1. Architectural Decisions

### Pure-Go Tray + Embedded Localhost UI
* **Decision Maker:** Human
* **Rejected / Waived:** Forking Python/PySide6 (`WritingTools`) or starting with Wails v3.
* **Chosen:** Pure-Go zero-CGO Windows tray daemon (`~10–15 MB` idle RAM) with live tray toggles and an embedded TypeScript localhost settings UI, compiling to a single `.exe` in CI without MinGW/CGO.

### Zero External Go Dependencies
* **Decision Maker:** Human
* **Chosen:** Use Go standard library `syscall.NewLazyDLL` directly for Win32 input, clipboard, hotkey, tray (`Shell_NotifyIconW`), and registry (`advapi32.dll`) calls instead of third-party Go wrapper modules.

### Single OpenAI-Compatible Client
* **Decision Maker:** Human
* **Chosen:** One `net/http` OpenAI-compatible client with named provider profiles and ordered fallback (covers Gemini, Groq, OpenRouter, DeepSeek, and local Ollama).

### Named-Mutex Single Instance
* **Decision Maker:** Agent
* **Chosen:** Acquire `Local\GrammarManager.SingleInstance` via `CreateMutexW` before any subsystem starts so a second launch exits cleanly instead of registering duplicate hotkeys or racing on `Ctrl+C`.
* **Code Anchors:** `internal/singleinstance/singleinstance_windows.go :: Acquire`, `cmd/grammar-manager/main.go :: main`

### Vite Owns Embedded Static Output
* **Decision Maker:** Agent
* **Chosen:** `internal/server/static/` holds Vite build output from `ui/src/` only; never hand-edit static files because `vite build --emptyOutDir` deletes uncommitted hand edits.
* **Code Anchors:** `ui/src/main.ts :: render`, `ui/package.json :: build`

### Original Preset Text Only (License Hygiene)
* **Decision Maker:** Agent
* **Chosen:** Author all nine rewrite presets directly in `internal/config/config.go`; never vendor copied GPL-3.0 source, prompt text, or preset JSON from third-party repos.
* **Code Anchors:** `internal/config/config.go :: DefaultPresets`, `internal/config/config.go :: ComposePresetPrompt`, `internal/config/config.go :: Config.ResolvePreset`

---

## 2. Engineering Traps

### Modifier Key Release Timing
* **Rule:** Poll `GetAsyncKeyState` until modifier keys release (~500ms safety timeout) and return `ErrModifiersHeld` if still held before `SendInput` (`Ctrl+C` or `Ctrl+V`) so held hotkey modifiers never misfire.
* **Code Anchors:** `internal/win32/input_windows.go :: WindowsBridge.WaitModifiersReleased`

### Clipboard Thread Affinity, Owner HWND & Non-Text Preservation
* **Rule:** Pin the OS thread with `runtime.LockOSThread()` across `OpenClipboard(ownerHWND)`..`CloseClipboard`, snapshot `CF_UNICODETEXT` before `Ctrl+C`, poll `GetClipboardSequenceNumber()` up to ~500ms, never call `EmptyClipboard()` on restore when `hadText == false` or `CopySelection` reported `changed == false` (so non-text clipboards like images/files stay intact), and wait ~120ms after `Ctrl+V` before restoring prior text.
* **Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`, `internal/win32/clipboard_windows.go :: WindowsBridge.CopySelection`, `internal/win32/clipboard_windows.go :: WindowsBridge.SnapshotClipboardText`, `internal/win32/clipboard_windows.go :: WindowsBridge.RestoreClipboardText`

### Foreground HWND Verification & Popup Refocus
* **Rule:** Capture `ForegroundWindow()` before copying or showing `SelectPresetPopup`; after the popup closes (`TrackPopupMenuEx` takes focus) or LLM inference finishes, call `FocusWindow` (when popup was shown) and verify `ForegroundWindow() == origHWND` before sending `Ctrl+V` — falling back to Clipboard-Only + toast on focus drift.
* **Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`, `internal/win32/input_windows.go :: WindowsBridge.ForegroundWindow`, `internal/win32/input_windows.go :: WindowsBridge.FocusWindow`, `internal/win32/popup_windows.go :: WindowsBridge.SelectPresetPopup`

### Overlapping Hotkey Drop (`TryLock`)
* **Rule:** Guard the capture-LLM-paste cycle with `r.mu.TryLock()` (plus post-completion `lastRun` debounce) so overlapping hotkey presses during slow LLM calls are dropped immediately instead of queuing behind a blocking lock.
* **Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`

### Hotkey Thread Bound (`LockOSThread`), Queue Init & Rollback
* **Rule:** `RegisterHotKey`, `UnregisterHotKey`, and `GetMessageW` must run on one `runtime.LockOSThread` goroutine; call `PeekMessageW(..., PM_NOREMOVE)` before signaling readiness, keep the loop alive if startup registration fails, serialize cross-thread rebinds with `updateMu` + `PostThreadMessageW` selecting on `done`, and roll back to the previous hotkey if a live rebind fails.
* **Code Anchors:** `internal/win32/hotkey_windows.go :: HotkeyManager.loop`, `internal/win32/hotkey_windows.go :: HotkeyManager.UpdateHotkey`

### Never Cast Raw `uintptr` to `unsafe.Pointer`
* **Rule:** Allocate a Go slice and copy across the Win32 boundary with `RtlMoveMemory` bounded by `GlobalSize`; `uintptr` -> `unsafe.Pointer` triggers `go vet` errors and GC hazards.
* **Code Anchors:** `internal/win32/clipboard_windows.go :: readUnicodeTextLocked`, `internal/win32/clipboard_windows.go :: WindowsBridge.WriteClipboardText`

### Loopback Settings Auth Token, API Key Redaction & Strict CSP
* **Rule:** Reject any request whose `Host` is not `127.0.0.1`/`localhost`/`::1`, reject cross-site writes via `Sec-Fetch-Site` and `Origin`, require per-session `X-GM-Token` (`#token=...` fragment bootstrapped into `sessionStorage`) on `/api/config` and `/api/test-provider`, redact stored `apiKey`s via `RedactedAPIKeySentinel`, and enforce `style-src 'self'` CSP (zero inline `style="..."` in `ui/src/`).
* **Code Anchors:** `internal/server/server.go :: requireLoopback`, `internal/server/server.go :: SettingsServer.authorizeAPI`, `internal/server/server.go :: SettingsServer.Token`, `internal/server/server.go :: redactConfig`
