# Grammar Manager — Architecture & Implementation Plan

## System Overview
Grammar Manager runs as a single zero-CGO Windows executable (`.exe`). The Go daemon owns the system tray, Win32 global hotkeys, foreground process inspection, clipboard choreography, and OpenAI-compatible LLM routing. A static TypeScript/HTML settings page is embedded via Go `embed` and served on `127.0.0.1` only when opened from the tray.

## Repository Layout
```text
cmd/grammar-manager/main.go        # Entrypoint: config load, OSBridge, tray & hotkey wiring
internal/config/config.go          # Persisted JSON config, defaults, and app blocklist matcher
internal/llm/router.go             # OpenAI-compatible net/http client + ordered provider fallback
internal/pipeline/pipeline.go      # Mutex + debounce orchestrator connecting Win32 <-> LLM
internal/win32/win32.go            # OSBridge interface (keeps pipeline testable off-Windows/in unit tests)
internal/win32/win32_windows.go    # Zero-CGO Win32 syscalls via golang.org/x/sys/windows (Phase 1)
internal/tray/tray.go              # Pure-Go Windows system tray menu & live toggles (Phase 2)
internal/server/server.go          # Localhost HTTP server + GET/PUT /api/config + embedded static UI
ui/                                # Minimal TypeScript + Vite settings frontend (builds into internal/server/static/)
```

---

### [FLOW: Hotkey-Clipboard-Pipeline] | Aliases: text capture, clipboard flow, rewrite pipeline
> **1-Line Summary:** End-to-end flow from global hotkey press to foreground app check, clipboard-safe copy, LLM rewrite with fallback, and paste or clipboard-only output.
* **Links:** `[FEATURE: System-Wide-Grammar-Fix]`, `[FEATURE: App-Blocklist-Per-App-Mode]`, `[TRAP: Modifier-Key-Release-Timing]`, `[TRAP: Clipboard-Polling-Over-Fixed-Sleep]`, `[TRAP: Overlapping-Hotkey-Serialization]`
* **Code Anchors:**
  * `internal/pipeline/pipeline.go :: Runner.HandleTrigger`
  * `internal/config/config.go :: Config.IsBlocklisted`

```mermaid
flowchart TD
    classDef trigger fill:#1e3a5f,stroke:#60a5fa,color:#f8fafc
    classDef win32 fill:#3b2f1e,stroke:#f59e0b,color:#fef3c7
    classDef llm fill:#1e3a2f,stroke:#34d399,color:#ecfdf5
    classDef ui fill:#3b1e4a,stroke:#c084fc,color:#faf5ff

    HK["Global Hotkey Pressed"]:::trigger --> LOCK["Acquire Mutex & Check Debounce"]:::win32
    LOCK --> WAIT["Wait for Modifier Key-Up"]:::win32
    WAIT --> FG["Check Foreground Process (.exe)"]:::win32
    FG --> SAVE["Snapshot Current Clipboard"]:::win32
    SAVE --> COPY["Send Ctrl+C & Poll Clipboard Sequence"]:::win32
    COPY --> ROUTE["LLM Router: Primary Profile"]:::llm
    ROUTE -- "Success" --> MODE{"Blocklisted App or Clipboard-Only?"}:::win32
    ROUTE -- "Error / Timeout" --> FALLBACK["Try Next Fallback Profile"]:::llm
    FALLBACK --> MODE
    MODE -- "No (Direct Replace)" --> PASTE["Write Result -> Send Ctrl+V -> Settle -> Restore Clipboard"]:::win32
    MODE -- "Yes (Safe Mode)" --> CLIP["Keep Result on Clipboard -> Windows Toast"]:::ui

    subgraph Legend
        L1["Trigger"]:::trigger
        L2["Win32 OS Layer"]:::win32
        L3["LLM Router"]:::llm
        L4["Tray / Toast UI"]:::ui
    end
```

**Walkthrough:** Pressing the global hotkey acquires the pipeline mutex and enforces a debounce window, waits for physical modifier keys to release, checks whether the active window is on the auto-paste blocklist, snapshots the clipboard, copies the highlighted text using clipboard sequence polling, sends it through the active OpenAI-compatible provider (with automatic fallback), and either pastes in place + restores the clipboard or leaves the result on the clipboard with a Windows toast notification.

---

### [SUBSYSTEM: Win32-Input-And-Window] | Aliases: win32 syscalls, hotkey, sendinput, foreground window
> **1-Line Summary:** Zero-CGO Win32 wrapper using `golang.org/x/sys/windows` for `RegisterHotKey`, `GetAsyncKeyState`, `SendInput`, clipboard APIs, and `GetForegroundWindow` -> process name resolution.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[TRAP: Modifier-Key-Release-Timing]`, `[TRAP: Clipboard-Polling-Over-Fixed-Sleep]`
* **Code Anchors:**
  * `internal/win32/win32.go :: OSBridge`
  * `internal/win32/win32_windows.go :: WindowsBridge`

### [SUBSYSTEM: LLM-Provider-Router] | Aliases: openai client, provider profiles, fallback router
> **1-Line Summary:** Standard `net/http` OpenAI-compatible chat-completions client with strict no-fluff system prompts, configurable timeout, and ordered fallback across user-defined provider profiles.
* **Links:** `[FEATURE: Multi-Provider-Profiles]`, `[DECISION: Single-OpenAI-Compatible-Client]`
* **Code Anchors:**
  * `internal/llm/router.go :: Router.FixGrammar`
  * `internal/llm/router.go :: buildAttemptOrder`
  * `internal/llm/router.go :: Router.callProfile`

### [SUBSYSTEM: Tray-And-Localhost-UI] | Aliases: systray, embedded ui, settings server
> **1-Line Summary:** Native Windows system tray menu with live state toggles (Active/Paused, Direct Replace/Clipboard-Only, Provider Profile switcher) and an on-demand `localhost` HTTP server serving embedded TypeScript/HTML settings.
* **Links:** `[FEATURE: Tray-Quick-Controls]`, `[DECISION: Pure-Go-Tray-Plus-Localhost-UI]`
* **Code Anchors:**
  * `internal/tray/tray.go :: Actions`
  * `internal/server/server.go :: SettingsServer`
  * `internal/server/assets.go :: StaticAssets`
  * `cmd/grammar-manager/main.go :: main`

---

## Phased Implementation Plan

### Phase 1 — Zero-CGO Win32 OS Layer & Pipeline Tests
* **Goal:** Make the core hotkey -> copy -> LLM -> paste/restore loop work end-to-end on Windows without CGO.
* **How we will build it:**
  1. Add `golang.org/x/sys` to `go.mod` and implement `WindowsBridge` in `internal/win32/` (split cleanly into `hotkey_windows.go`, `clipboard_windows.go`, `input_windows.go`, `toast_windows.go`).
  2. **Hotkey loop:** Lock an OS thread (`runtime.LockOSThread()`), call `RegisterHotKey`, run a `GetMessageW` loop, and support live re-registration when the user changes their hotkey in Settings.
  3. **Modifier release:** Poll `GetAsyncKeyState` for `VK_CONTROL`, `VK_MENU` (Alt), `VK_SHIFT`, and `VK_LWIN`/`VK_RWIN` every 10ms until released (capped at ~150ms) before injecting `Ctrl+C`.
  4. **Clipboard capture:** Record `GetClipboardSequenceNumber()`, inject `Ctrl+C` via `SendInput`, and poll `GetClipboardSequenceNumber()` every 15ms (up to ~350ms) until it changes before reading `CF_UNICODETEXT`.
  5. **Foreground app check:** Call `GetForegroundWindow` -> `GetWindowThreadProcessId` -> `OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION)` -> `QueryFullProcessImageNameW` -> base filename (e.g., `WindowsTerminal.exe`).
  6. **Tests:** Add `internal/pipeline/pipeline_test.go` using a mock `OSBridge` to verify Direct Replace + restore, Blocklist -> Clipboard-Only fallback, and LLM error -> clipboard restore.

### Phase 2 — Pure-Go System Tray & Live Config State
* **Goal:** Give instant tray-level control without ever opening a browser window.
* **How we will build it:**
  1. Add a zero-CGO Windows tray package (`gogpu/systray` or `energye/systray`) in `internal/tray/tray.go`.
  2. Wire a thread-safe config store shared between `tray`, `pipeline`, and `server` so toggling **Enabled**, **Direct Replace vs. Clipboard-Only**, or **Active Provider** from the tray persists immediately to `%APPDATA%\GrammarManager\config.json` and reflects in the localhost UI (and vice versa).
  3. Start the `127.0.0.1` settings HTTP server lazily on first "Open Settings" click (or bind on localhost with minimal idle footprint) and launch the default browser via `rundll32 url.dll,FileProtocolHandler`.

### Phase 3 — Embedded TypeScript Settings UI (`ui/`)
* **Goal:** Clean, responsive Light/Dark settings page embedded directly inside the Go `.exe`.
* **How we will build it:**
  1. Build a lightweight vanilla TypeScript + Vite app in `ui/src/` (no heavy framework) with WCAG AA/AAA Light & Dark themes.
  2. Provide sections for: **Provider Profiles** (add/edit/delete OpenAI-compatible endpoints, drag/reorder fallback priority, "Test Connection" button), **Hotkey & Mode** (Direct Replace vs. Clipboard-Only, Toast toggle), **App Blocklist** (comma/tag list of `.exe` names), and **System Prompt** editor with reset-to-default.
  3. Run `npm run build` in CI (and on release) so Vite outputs into `internal/server/static/` right before `go build`, producing a single standalone `grammar-manager.exe`.

### Phase 4 — Packaging, Autostart & Cloud Releases
* **Goal:** Polished Windows daily-driver distribution.
* **How we will build it:**
  1. Build with `-ldflags="-H=windowsgui -s -w"` in GitHub Actions so no console window flashes on launch.
  2. Add optional "Start with Windows" tray toggle (writing/removing `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\GrammarManager`).
  3. Attach portable `grammar-manager.exe` binaries on tag-triggered `vX.Y.Z` GitHub Releases.