# Grammar Manager — Decisions & Traps

## Architectural Decisions

### [DECISION: Pure-Go-Tray-Plus-Localhost-UI] | Aliases: path a, no wails v1, zero cgo
> **1-Line Summary:** `[DECIDED BY: HUMAN]` Build v1 as a pure-Go zero-CGO Windows tray daemon with live tray toggles and an embedded TypeScript localhost settings UI instead of forking Python/PySide6 (`WritingTools`) or starting with Wails v3.
* **Links:** `[FEATURE: Tray-Quick-Controls]`, `[WISHLIST: Wails-Floating-Overlay]`
* **Rationale:** Keeps idle RAM at ~10-15 MB, produces a single fast-compiling Windows `.exe` in GitHub Actions without MinGW/CGO, and leaves the Go core cleanly decoupled if a Wails v3 overlay is ever added later.

### [DECISION: Zero-External-Go-Dependencies] | Aliases: stdlib syscalls, no go.sum drift, syscall lazydll
> **1-Line Summary:** Use Go standard library `syscall.NewLazyDLL` directly for Win32 input, clipboard, hotkey, tray (`Shell_NotifyIconW`), and registry (`advapi32.dll`) calls instead of pulling third-party Go wrapper modules.
* **Links:** `[SUBSYSTEM: Win32-Input-And-Window]`, `[SUBSYSTEM: Tray-And-Localhost-UI]`
* **Rationale:** Eliminates third-party Go dependency churn and `go.sum` overhead, keeps binary size minimal, and compiles offline with zero CGO on any Go 1.24 toolchain.

### [DECISION: Single-OpenAI-Compatible-Client] | Aliases: openai api, multi provider
> **1-Line Summary:** `[DECIDED BY: HUMAN]` Use one OpenAI-compatible HTTP client with named provider profiles and fallback rather than separate per-vendor SDKs.
* **Links:** `[FEATURE: Multi-Provider-Profiles]`, `[SUBSYSTEM: LLM-Provider-Router]`
* **Rationale:** Gemini, Groq, OpenRouter, DeepSeek, and local Ollama all expose OpenAI-compatible `/chat/completions` endpoints.

### [DECISION: Named-Mutex-Single-Instance] | Aliases: one instance, duplicate tray, hotkey conflict
> **1-Line Summary:** `[DECIDED BY: AGENT]` Acquire `Local\GrammarManager.SingleInstance` via `CreateMutexW` before any subsystem starts, so a second launch exits instead of registering a duplicate hotkey and tray icon.
* **Links:** `[FEATURE: Tray-Quick-Controls]`, `[TRAP: Hotkey-Thread-Bound]`
* **Rationale:** Two instances both call `RegisterHotKey` for the same chord and both inject `Ctrl+C`, which corrupts the clipboard. The check runs first so a failed acquisition cannot leave a half-wired daemon behind.
* **Code Anchors:** `internal/singleinstance/singleinstance_windows.go :: Acquire`, `cmd/grammar-manager/main.go :: main`

### [DECISION: Vite-Owns-Embedded-Static-Dir] | Aliases: one ui source, no duplicate app.js
> **1-Line Summary:** `[DECIDED BY: AGENT]` `internal/server/static/` is exclusively Vite build output generated from `ui/src/`; hand-written HTML/CSS/JS is not committed there.
* **Links:** `[SUBSYSTEM: Tray-And-Localhost-UI]`, `[FEATURE: Tray-Quick-Controls]`
* **Rationale:** Hand-maintaining a second copy of the settings page next to the TypeScript source causes the two to drift, and `vite build --emptyOutDir` silently deletes any committed file that Vite did not produce.
* **Rule:** Edit `ui/src/` and run `cd ui && npm run build`; commit the regenerated output together with the source change.
* **Code Anchors:** `ui/src/main.ts :: render`, `ui/package.json :: build`

### [DECISION: Original-Preset-Text-Only] | Aliases: no vendored source, licence hygiene, preset wording
> **1-Line Summary:** `[DECIDED BY: AGENT]` Rewrite presets live as original Go constants in `internal/config/config.go`; no third-party source, prompt text, or JSON preset file is vendored into this repo.
* **Links:** `[FEATURE: Multi-Provider-Profiles]`, `[WISHLIST: Multiple-Tone-Presets]`
* **Rationale:** An earlier revision committed verbatim GPL-3.0 source excerpts under `docs/reference/`. Those files were never compiled, embedded, or executed, but they contradicted the licence of this project and the claims in `THIRD_PARTY_NOTICES.md`. Rewriting the nine preset categories with original wording removes the conflict and simultaneously implements the deferred tone-preset wishlist item.
* **Rule:** Never commit copied source, prompt text, or preset JSON from another project. Describe the behaviour in your own words and reimplement it.
* **Code Anchors:** `internal/config/config.go :: DefaultPresets`, `internal/config/config.go :: ComposePresetPrompt`, `internal/config/config.go :: Config.ResolvePreset`

---

## Engineering Traps

### [TRAP: Modifier-Key-Release-Timing] | Aliases: hotkey misfire, stuck ctrl, sendinput timing
> **1-Line Summary:** Simulating `Ctrl+C` while the user's fingers are still holding hotkey modifiers (`Ctrl`/`Alt`/`Shift`) causes Windows to misfire or type stray characters.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[SUBSYSTEM: Win32-Input-And-Window]`
* **Protected Code Anchors:** `internal/win32/input_windows.go :: WindowsBridge.WaitModifiersReleased`
* **Rule:** Poll `GetAsyncKeyState` until modifier keys are released (with a short safety timeout of ~150ms) before dispatching `SendInput` for `Ctrl+C` or `Ctrl+V`.

### [TRAP: Clipboard-Rich-Format-Preservation] | Aliases: clipboard wipe, restore clipboard
> **1-Line Summary:** Overwriting the clipboard during `Ctrl+C` / `Ctrl+V` wipes the user's previously copied content unless snapshotted and restored after paste completes.
* **Links:** `[FEATURE: System-Wide-Grammar-Fix]`, `[FLOW: Hotkey-Clipboard-Pipeline]`
* **Protected Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`
* **Rule:** Snapshot `CF_UNICODETEXT` before simulating `Ctrl+C`, wait briefly (~120ms) after simulating `Ctrl+V` so the target app finishes reading the pasted text, and then restore the original clipboard content.

### [TRAP: Clipboard-Polling-Over-Fixed-Sleep] | Aliases: slow electron copy, clipboard race, sequence number
> **1-Line Summary:** Electron apps, browsers, and Word populate the Windows clipboard asynchronously after `Ctrl+C`; a fixed short sleep reads stale clipboard data.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[SUBSYSTEM: Win32-Input-And-Window]`
* **Protected Code Anchors:** `internal/win32/clipboard_windows.go :: WindowsBridge.CopySelection`
* **Rule:** Capture `GetClipboardSequenceNumber()` right before sending `Ctrl+C` and poll it every ~15ms (up to ~350ms) until it increments before reading `CF_UNICODETEXT`.

### [TRAP: Overlapping-Hotkey-Serialization] | Aliases: double trigger, clipboard mutex, hotkey debounce
> **1-Line Summary:** Rapidly pressing the global hotkey twice causes two concurrent `Ctrl+C` / restore sequences to race and corrupt the clipboard.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[FEATURE: System-Wide-Grammar-Fix]`
* **Protected Code Anchors:** `internal/pipeline/pipeline.go :: Runner.HandleTrigger`
* **Rule:** Guard the entire capture-LLM-paste cycle with a `sync.Mutex` and ignore triggers within a short debounce window (~400ms).

### [TRAP: Hotkey-Thread-Bound] | Aliases: registerhotkey thread, cross-thread rebind, message queue
> **1-Line Summary:** `RegisterHotKey` with a null window posts `WM_HOTKEY` to the calling thread's message queue, so registering, unregistering, and pumping must all happen on one `runtime.LockOSThread` goroutine.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[SUBSYSTEM: Win32-Input-And-Window]`, `[DECISION: Named-Mutex-Single-Instance]`
* **Protected Code Anchors:** `internal/win32/hotkey_windows.go :: HotkeyManager.loop`, `internal/win32/hotkey_windows.go :: HotkeyManager.UpdateHotkey`
* **Rule:** Never call `RegisterHotKey`/`UnregisterHotKey` from another goroutine. Queue a rebind by recording the pending spec and posting `wmUpdateHotkey` with `PostThreadMessageW` to the loop thread, then wait for its result.

### [TRAP: Unsafe-Pointer-From-Uintptr] | Aliases: go vet unsafe, gc pointer, globallock deref
> **1-Line Summary:** Converting a raw `uintptr` returned by a syscall into `unsafe.Pointer` is both a live-GC hazard and a `go vet` error, which fails CI.
* **Links:** `[SUBSYSTEM: Win32-Input-And-Window]`, `[TRAP: Clipboard-Polling-Over-Fixed-Sleep]`
* **Protected Code Anchors:** `internal/win32/clipboard_windows.go :: readUnicodeTextLocked`, `internal/win32/clipboard_windows.go :: WindowsBridge.WriteClipboardText`
* **Rule:** Allocate a Go slice, then copy across the boundary with `RtlMoveMemory` on both sides. Bound the read with `GlobalSize` before copying — the previous implementation read a fixed 4M runes from an unchecked `GlobalLock` pointer.

### [TRAP: Loopback-Settings-CSRF] | Aliases: dns rebinding, origin check, api key overwrite
> **1-Line Summary:** A settings API bound to `127.0.0.1` is still reachable from any web page the user visits, so without a `Host`/`Origin` check a malicious site can overwrite API keys and the hotkey.
* **Links:** `[SUBSYSTEM: Tray-And-Localhost-UI]`, `[FEATURE: Tray-Quick-Controls]`
* **Protected Code Anchors:** `internal/server/server.go :: requireLoopback`, `internal/server/server.go :: isLoopbackHost`
* **Rule:** Reject any request whose `Host` is not `127.0.0.1`/`localhost`/`::1`, and reject non-`GET` requests whose `Origin` does not match the host.