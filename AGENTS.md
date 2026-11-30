# Grammar Manager — Project Instructions

- **Project:** Grammar Manager (`https://github.com/Mostakim2005/grammar-manager`)
- **Stack:** Pure Go (zero-CGO Win32 syscalls via `golang.org/x/sys/windows` + tray daemon) + embedded TypeScript/HTML localhost UI (`embed`)
- **Verification Mode:** GitHub-First (`.github/workflows/ci.yml` runs UTF-8 no-BOM check + `go vet ./...` + `go test -v ./...`)
- **Commands:**
  - Go tests: `go test -v ./...`
  - UI build (Phase 3): `cd ui && npm run build` (outputs into `internal/server/static/`)
- **Layout:**
  - `cmd/grammar-manager/` — Daemon entrypoint
  - `internal/{config,llm,pipeline,win32,tray,server}/` — Core Go packages
  - `ui/` — Embedded TypeScript localhost settings UI
  - `docs/` — `PRODUCT.md`, `ARCHITECTURE.md`, `DECISIONS_AND_TRAPS.md`
  - `reference/WritingTools/` — Local-only gitignored clone of `theJayTea/WritingTools`
- **Key Traps:**
  - `[TRAP: Modifier-Key-Release-Timing]` — Poll `GetAsyncKeyState` until modifier keys release before `SendInput`.
  - `[TRAP: Clipboard-Rich-Format-Preservation]` — Snapshot clipboard before `Ctrl+C` and restore after `Ctrl+V` settles (~120ms).
  - `[TRAP: Clipboard-Polling-Over-Fixed-Sleep]` — Poll `GetClipboardSequenceNumber()` instead of a fixed sleep after `Ctrl+C`.
  - `[TRAP: Overlapping-Hotkey-Serialization]` — Serialize triggers with a mutex + debounce window.