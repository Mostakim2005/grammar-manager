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
* **Rule:** Poll `GetAsyncKeyState` until modifier keys release (~150ms safety timeout) before dispatching `SendInput` for `Ctrl+C` or `Ctrl+V` so held hotkey modifiers don't cause misfires.
* **Code Anchors:** `internal/win32/input_windows.go :: WindowsBridge.WaitModifiersReleased`

### Clipboard Snapshot, Sequence Polling & Restore
* **Rule:** Snapshot `CF_UNICODETEXT` before `Ctrl+C`, capture `GetClipboardSequenceNumber()` and poll every ~15ms (up to ~350ms) until it increments (Electron/browsers populate asynchronously), then wait ~120ms after `Ctrl+V` before restoring original clipboard text.
* **Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`, `internal/win32/clipboard_windows.go :: WindowsBridge.CopySelection`

### Overlapping Hotkey Serialization
* **Rule:** Guard the entire capture-LLM-paste cycle with a `sync.Mutex` and ignore triggers within a ~400ms debounce window.
* **Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`

### Hotkey Thread Bound (`LockOSThread`)
* **Rule:** `RegisterHotKey`, `UnregisterHotKey`, and `GetMessageW` must run on one `runtime.LockOSThread` goroutine; cross-thread rebinds must post `wmUpdateHotkey` via `PostThreadMessageW`.
* **Code Anchors:** `internal/win32/hotkey_windows.go :: HotkeyManager.loop`, `internal/win32/hotkey_windows.go :: HotkeyManager.UpdateHotkey`

### Never Cast Raw `uintptr` to `unsafe.Pointer`
* **Rule:** Allocate a Go slice and copy across the Win32 boundary with `RtlMoveMemory` bounded by `GlobalSize`; `uintptr` -> `unsafe.Pointer` triggers `go vet` errors and GC hazards.
* **Code Anchors:** `internal/win32/clipboard_windows.go :: readUnicodeTextLocked`, `internal/win32/clipboard_windows.go :: WindowsBridge.WriteClipboardText`

### Loopback Settings Server CSRF Guard
* **Rule:** Reject any request whose `Host` is not `127.0.0.1`/`localhost`/`::1`, and reject non-`GET` requests whose `Origin` does not match the loopback host.
* **Code Anchors:** `internal/server/server.go :: requireLoopback`, `internal/server/server.go :: isLoopbackHost`
