# Project Operating Instructions (`AGENTS.md`)
> **Scope:** Repo-specific facts only (inherits universal workflow from global `AGENTS.md` — never duplicate it here).

## 1. Run & Recover (Quickstart for Humans & Low-Quota Models)
* **Build UI & Run Go Tests:** `cd ui && npm install && npm run build && cd .. && go test -v ./...`
* **Diagnostics & Smoke Test:** `.\doctor.bat --json` and `.\doctor.bat --smoke` *(see `docs/RUNBOOK.md`)*
* **Build Windows GUI Binary:** `go build -ldflags="-H=windowsgui -s -w" -o build/grammar-manager.exe ./cmd/grammar-manager`
* **Launch Daemon:** `.\build\grammar-manager.exe` *(system tray icon + lazy `127.0.0.1` localhost settings server)*
* **If Broken:** Run `.\doctor.bat --smoke`, `go vet ./...`, and `python scripts/validate-repo.py`; check Section 5 traps, `docs/RUNBOOK.md`, and `docs/DECISIONS_AND_TRAPS.md` before changing code.
* **Doc Impact Check:** `python "%USERPROFILE%\.agent-framework\skills\repo-sync\scripts\doc_graph.py" impact --git-diff .`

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
* `scripts/` — `validate-repo.py`, `report-ci-failure.py`, and `doctor.py` (with root `doctor.bat`)
* `docs/` — `PRODUCT.md` (Intent), `DECISIONS_AND_TRAPS.md` (Choices & Traps), `ARCHITECTURE.md` (Execution), `RUNBOOK.md` (Operations)
* `reference/WritingTools/` — Local-only gitignored clone of `theJayTea/WritingTools`

## 5. Critical Trap Warnings (1-Line Pointers)
*(Full rationale and `file :: symbol` anchors live in `docs/DECISIONS_AND_TRAPS.md`.)*
* **Modifier Key Release Timing:** Poll `GetAsyncKeyState` up to ~500ms and fail with `ErrModifiersHeld` if still held before `SendInput`.
* **Clipboard Thread Affinity & Non-Text Safety:** Pin `LockOSThread()` across `OpenClipboard(ownerHWND)`..`CloseClipboard`, poll `GetClipboardSequenceNumber()`, and never call `EmptyClipboard()` when `hadText == false` or `!changed`.
* **Foreground HWND Drift & Popup Refocus:** Verify `ForegroundWindow() == origHWND` (refocusing after `SelectPresetPopup`) before `Ctrl+V`; fall back to Clipboard-Only on drift.
* **Overlapping Hotkey Drop:** Use `TryLock()` + post-run debounce so in-flight LLM triggers drop overlapping presses instead of queuing.
* **Hotkey Thread Bound & Rollback:** `PeekMessageW` initializes the `LockOSThread` queue; keep the loop alive on startup failure and roll back failed live rebinds.
* **Unsafe Pointer From `uintptr`:** Never convert a raw `uintptr` to `unsafe.Pointer`; copy via `RtlMoveMemory` into a Go slice.
* **Loopback Auth, Redaction & CSP:** Enforce `Host`, `Sec-Fetch-Site`/`Origin`, `X-GM-Token`, API key redaction (`RedactedAPIKeySentinel`), and strict `style-src 'self'` CSP.

<!-- gitnexus:start -->
# GitNexus — Code Intelligence

This project is indexed by GitNexus as **grammar-manager** (710 symbols, 1604 relationships, 59 execution flows).

> Index stale? Run `node .gitnexus/run.cjs analyze --index-only` from the project root — it auto-selects an available runner. No `.gitnexus/run.cjs` yet? Bootstrap with `npx`, `bunx`, or `pnpm dlx` — e.g. `bunx gitnexus@latest analyze` (npm 11 npx crash; #1939).

## Always Do

- **MUST run impact before editing.** Use `impact({target: "symbolName", direction: "upstream"})` or `node .gitnexus/run.cjs impact "symbolName" --direction upstream --repo .`; report callers, processes, and risk. Never substitute grep for graph analysis.
- **MUST analyze graph changes before committing.** Use `detect_changes({scope: "all"})` (MCP) or `node .gitnexus/run.cjs detect-changes --scope all --repo .` (CLI fallback). `partial: true` or `truncated: true` is not a clean check — a zero means unseen, not unaffected; re-run it. For regression review: `detect_changes({scope: "compare", base_ref: "main"})` or `node .gitnexus/run.cjs detect-changes --scope compare --base-ref "main" --repo .`.
- MUST warn on HIGH/CRITICAL `risk` pre-edit; never use `riskSharedAxes` to waive a HIGH/CRITICAL `risk` warning. Compare File/symbol: MCP File omits axes; Graph-RAG expands File.
- **MUST treat `risk: UNKNOWN` as unresolved, not as low.** An empty caller set is not evidence the symbol is unused — it can also mean the callers are not resolvable by the index (plain-object property access, dynamic dispatch, cross-language calls). `impact` pairs `UNKNOWN` with a `riskNote` saying so. Confirm with a text search before treating the symbol as safe to change or delete; do not proceed on the strength of a zero.
- **MUST use `query({search_query: "concept"})` for concepts/flows, `context({name: "symbolName"})` for a named symbol, or `impact` for blast radius, on read-only callers, dependencies, imports, or execution flow.** Graph first; text search only for empty/`UNKNOWN`/literals.
- For security review, `explain({target: "fileOrSymbol"})` lists taint findings (source→sink flows; needs `analyze --pdg`).

## Never Do

- NEVER edit a function, class, or method before MCP/CLI impact analysis.
- NEVER ignore HIGH or CRITICAL risk warnings from impact analysis, and never read `UNKNOWN` as an all-clear — it means the walk could not answer, which is the one verdict that requires confirming by other means.
- NEVER rename symbols with find-and-replace — use `rename` which understands the call graph.
- NEVER commit before MCP/CLI graph change analysis.

## Resources

| Resource | Use for |
| --- | --- |
| `gitnexus://repo/grammar-manager/context` | Codebase overview, check index freshness |
| `gitnexus://repo/grammar-manager/clusters` | All functional areas |
| `gitnexus://repo/grammar-manager/processes` | All execution flows |
| `gitnexus://repo/grammar-manager/process/{name}` | Step-by-step execution trace |

## CLI

| Task | Read this skill file |
| --- | --- |
| Understand architecture / "How does X work?" | `.claude/skills/gitnexus-exploring/SKILL.md` |
| Blast radius / "What breaks if I change X?" | `.claude/skills/gitnexus-impact-analysis/SKILL.md` |
| Trace bugs / "Why is X failing?" | `.claude/skills/gitnexus-debugging/SKILL.md` |
| Rename / extract / split / refactor | `.claude/skills/gitnexus-refactoring/SKILL.md` |
| Tools, resources, schema reference | `.claude/skills/gitnexus-guide/SKILL.md` |
| Index, status, clean, wiki CLI commands | `.claude/skills/gitnexus-cli/SKILL.md` |

<!-- gitnexus:end -->
