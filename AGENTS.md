# Project Operating Instructions (`AGENTS.md`)
> **Scope:** Repo-specific facts only (inherits universal workflow from global `AGENTS.md` — never duplicate it here).

## 1. Run & Recover (Quickstart for Humans & Low-Quota Models)
* **Build UI & Run Go Tests:** `cd ui && npm install && npm run build && cd .. && go test -v ./...`
* **Build Windows GUI Binary:** `go build -ldflags="-H=windowsgui -s -w" -o grammar-manager.exe ./cmd/grammar-manager`
* **Launch Daemon:** `.\grammar-manager.exe` *(system tray icon + lazy `127.0.0.1` localhost settings server)*
* **If Broken:** Run `go vet ./...`, `go test -v ./...`, and `python scripts/validate-repo.py`; check Section 5 traps and `docs/DECISIONS_AND_TRAPS.md` before changing code.

## 2. Repository Identity & Stack
* **Project Name:** Grammar Manager (`grammar-manager`)
* **Verification Mode:** `[GitHub-First (Remote Configured)]` — `https://github.com/Mostakim2005/grammar-manager`, authoritative runner `.github/workflows/ci.yml`
* **Runtime / Language:** Pure Go stdlib (zero CGO, zero external Go modules; Win32 syscalls via `syscall.NewLazyDLL`) + embedded TypeScript/HTML UI (`go:embed`)
* **Framework / Host:** Windows System Tray (`Shell_NotifyIconW`) + lazy `127.0.0.1` localhost Vite/TypeScript settings page
* **Target OS / Build Output:** Windows 10/11 x64 portable GUI binary (`grammar-manager.exe` via `-H=windowsgui -s -w`)
* **Shared Libraries & Local Ports:** None (ephemeral loopback `127.0.0.1` settings HTTP server opened on demand from the tray)
* **Integrates With:** OpenAI-compatible LLM endpoints (Gemini, Groq, OpenRouter, DeepSeek, local Ollama) and Windows clipboard/hotkeys

## 3. Verification & Build Commands
* **Static Type Check & UI Build:** `cd ui && npm install && npm run build` *(outputs into `internal/server/static/`)*
* **Go Vet & Unit Tests:** `go vet ./...` and `go test -v ./...`
* **Build Windows Binary:** `go build -ldflags="-H=windowsgui -s -w" -o grammar-manager.exe ./cmd/grammar-manager`
* **Structure & Hygiene:** `python scripts/validate-repo.py`

## 4. Repository Layout
* `cmd/grammar-manager/` — Daemon entrypoint wiring `config.Store`, `win32.HotkeyManager`, `pipeline.Runner`, `tray.Tray`, and lazy `server.SettingsServer`
* `internal/{config,llm,pipeline,win32,tray,server,singleinstance}/` — Core Go packages (`*_windows.go` + `*_stub.go` build tags)
* `ui/` — Embedded TypeScript localhost settings UI (`ui/src/`); `npm run build` regenerates `internal/server/static/`
* `scripts/` — `validate-repo.py` and `report-ci-failure.py` (shared Agents Framework CI helpers)
* `docs/` — `PRODUCT.md` (Intent), `DECISIONS_AND_TRAPS.md` (Choices & Traps), `ARCHITECTURE.md` (Execution)
* `reference/WritingTools/` — Local-only gitignored clone of `theJayTea/WritingTools`

## 5. Critical Trap Warnings (1-Line Pointers)
*(Full rationale and `file :: symbol` anchors live in `docs/DECISIONS_AND_TRAPS.md`.)*
* **Modifier Key Release Timing:** Poll `GetAsyncKeyState` until modifier keys release before `SendInput`.
* **Clipboard Rich-Format Snapshot & Polling:** Snapshot clipboard before `Ctrl+C`, poll `GetClipboardSequenceNumber()` instead of fixed sleep, and restore after `Ctrl+V` settles (~120ms).
* **Overlapping Hotkey Serialization:** Serialize triggers with a mutex + debounce window.
* **Hotkey Thread Bound:** `RegisterHotKey`/`UnregisterHotKey`/`GetMessageW` must share one `LockOSThread` thread; cross-thread rebinds go through `PostThreadMessageW`.
* **Unsafe Pointer From `uintptr`:** Never convert a raw `uintptr` to `unsafe.Pointer`; copy via `RtlMoveMemory` into a Go slice.
* **Loopback Settings CSRF:** Settings server must verify loopback `Host` and reject mismatched `Origin` on writes.
