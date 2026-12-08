# Operations Runbook & Recovery Guide (`RUNBOOK.md`)
Milestone operations guide so humans and low-quota / weaker models can build, run, diagnose, and recover `Grammar Manager` deterministically. *(Update at milestones or port/CLI changes — not on every routine commit.)*

## 1. Quickstart Commands
* **Build UI & Binary:** `cd ui && npm install && npm run build && cd .. && go build -trimpath -ldflags="-H=windowsgui -s -w" -o build/grammar-manager.exe ./cmd/grammar-manager`
* **Start Daemon:** `Start-Process .\build\grammar-manager.exe` *(system tray icon; opens lazy `127.0.0.1` settings UI via Tray -> Open Settings...)*
* **Stop Daemon:** Right-click tray icon -> `Quit` *(or `Stop-Process -Name grammar-manager -ErrorAction SilentlyContinue`)*
* **Health Check (Human):** `.\doctor.bat`
* **Health Check (JSON):** `.\doctor.bat --json`
* **Smoke Test:** `.\doctor.bat --smoke`
* **Safe Config Reset:** `Remove-Item "$env:APPDATA\GrammarManager\config.json" -ErrorAction SilentlyContinue` *(restarts with `DefaultConfig()` on next launch)*

## 2. Daemon & Localhost API Reference
*(Grammar Manager is a headless Windows tray daemon with an on-demand `127.0.0.1` settings server — default port `38471`, falling back to an ephemeral loopback port if busy.)*

| Surface / Endpoint | Purpose | Auth / Guard | Notes |
| :--- | :--- | :--- | :--- |
| System Tray Menu | Toggle Active/Paused, Direct Replace, Selection Popup, Preset, Provider, Autostart, Open Settings, Quit | Local desktop session | Re-adds icon automatically on `TaskbarCreated` |
| `GET /api/health` | Liveness check (`{"status":"ok"}`) | Loopback `Host` | Available only while Settings server is started |
| `GET /api/config` | Read config JSON (API keys redacted as `__GM_REDACTED__`) | Loopback `Host` + `X-GM-Token` | Token passed to browser in `#token=...` fragment |
| `PUT /api/config` | Validate & atomically save config + live-rebind hotkey | Loopback `Host`, `Origin`/`Sec-Fetch-Site`, `X-GM-Token` | Rolls back hotkey if `RegisterHotKey` fails |
| `POST /api/test-provider` | Test OpenAI-compatible provider latency | Loopback `Host`, `Origin`/`Sec-Fetch-Site`, `X-GM-Token` | Resolves `__GM_REDACTED__` from stored config |

## 3. Targeted Test & Smoke Matrix
*(Run the targeted package tests below instead of guessing file paths.)*

| Feature / Area | Targeted Unit Test Command | 1-Line Smoke Check |
| :--- | :--- | :--- |
| Config, Presets & Store | `go test -v -count=1 ./internal/config/...` | `.\doctor.bat --json` |
| LLM Router & URL Checks | `go test -v -count=1 ./internal/llm/...` | `go vet ./internal/llm/...` |
| Hotkey -> Clipboard -> Paste Pipeline | `go test -v -count=1 ./internal/pipeline/...` | `go vet ./internal/pipeline/...` |
| Loopback Settings Server & Auth | `go test -v -count=1 ./internal/server/...` | `cd ui && npm run build` |
| Win32 Hotkeys, Clipboard & Popup | `go test -v -count=1 ./internal/win32/...` | `go vet ./internal/win32/...` |
| Full Repo Hygiene & Anchor Parity | `python scripts/validate-repo.py` | `.\doctor.bat --smoke --json` |

## 4. Diagnostics, Config & Local Provider Setup
* **Diagnostic Report:** Run `.\doctor.bat --report` to write a Markdown report to `%USERPROFILE%\Downloads\Grammar Manager - Diagnostic Report.md`.
* **Config Location:** `%APPDATA%\GrammarManager\config.json` *(written atomically via `config-*.tmp`)*.
* **Single-Instance Mutex:** `Local\GrammarManager.SingleInstance` prevents duplicate daemons.
* **Using Local `cliProxyApi`:** Add a provider profile in Settings with Base URL `http://127.0.0.1:8317/v1` and your configured model/key.

## 5. Common Failures & Exact Fixes

| Symptom / Error | Likely Cause | Exact Fix |
| :--- | :--- | :--- |
| `Could not bind hotkey ...` balloon | Another app owns that global hotkey | Open Settings from tray, record a free hotkey (e.g., `Ctrl+Alt+Shift+G`), and save |
| `Session token missing` in Settings UI | Page was opened without `#token=...` or stale tab reused | Close tab and click **Open Settings...** from the system tray |
| `Auto-paste blocked` / `Copy failed` toast | Foreground window runs elevated (Admin/UIPI) | Copy/paste manually (fixed text remains on clipboard) or add app to Blocklist |
| `Window focus changed` toast | Active window changed during LLM inference | Paste manually from clipboard; fixed text is preserved |
| `ui/` build error or stale embedded UI | `node_modules` missing or Vite output outdated | Run `cd ui && npm ci && npm run build` |
