# Grammar Manager — Architecture & Implementation Plan

## System Overview
Grammar Manager runs as a single zero-CGO, zero-external-dependency Windows executable (`.exe`). The Go daemon owns the system tray, Win32 global hotkeys, foreground process inspection, clipboard choreography, HKCU Run autostart, and OpenAI-compatible LLM routing using pure Go standard library syscalls (`syscall.NewLazyDLL`). A static TypeScript/HTML settings page is embedded via Go `embed` and served lazily on `127.0.0.1` only when opened from the tray.

## Repository Layout
```text
cmd/grammar-manager/main.go        # Entrypoint: config.Store, OSBridge, HotkeyManager, tray & lazy server
internal/config/config.go          # Persisted JSON config, defaults, Clone(), and app blocklist matcher
internal/config/store.go           # Thread-safe live config.Store with atomic save & subscriber callbacks
internal/llm/router.go             # OpenAI-compatible net/http client + fallback + sentinel + TestConnection
internal/pipeline/pipeline.go      # Mutex + debounce orchestrator connecting Win32 <-> LLM
internal/win32/win32.go            # OSBridge & HotkeyListener interfaces + cross-platform ParseHotkey
internal/win32/*_windows.go        # Zero-CGO Win32 syscalls (hotkey, input, clipboard, toast, autostart)
internal/win32/*_stub.go           # Non-Windows stubs for cross-platform compilation & tests
internal/singleinstance/           # Named-mutex guard so only one daemon instance runs
internal/tray/tray.go              # System tray Actions interface
internal/tray/tray_windows.go      # Pure-Go Shell_NotifyIconW + popup menu + balloon notifications
internal/server/server.go          # Lazy 127.0.0.1 HTTP server + /api/config + /api/test-provider + /api/health + loopback guard
internal/server/static/            # Vite build output embedded via go:embed (never hand-edited)
ui/                                # Vanilla TypeScript + Vite settings frontend source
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

**Walkthrough:** Pressing the global hotkey acquires the pipeline mutex and enforces a debounce window, waits for physical modifier keys to release, checks whether the active window is on the auto-paste blocklist, snapshots the clipboard, copies the highlighted text using clipboard sequence polling, sends it through the active OpenAI-compatible provider (with automatic fallback), and either pastes in place + restores the clipboard or leaves the result on the clipboard with a Windows tray balloon notification.

---

### [SUBSYSTEM: Win32-Input-And-Window] | Aliases: win32 syscalls, hotkey, sendinput, foreground window, autostart
> **1-Line Summary:** Zero-CGO Win32 wrapper using Go stdlib `syscall.NewLazyDLL` for `RegisterHotKey`, `GetAsyncKeyState`, `SendInput`, clipboard APIs, foreground process resolution, and HKCU Run autostart.
* **Links:** `[FLOW: Hotkey-Clipboard-Pipeline]`, `[TRAP: Modifier-Key-Release-Timing]`, `[TRAP: Clipboard-Polling-Over-Fixed-Sleep]`
* **Code Anchors:**
  * `internal/win32/win32.go :: OSBridge`
  * `internal/win32/hotkey_windows.go :: HotkeyManager`
  * `internal/win32/input_windows.go :: WindowsBridge.WaitModifiersReleased`
  * `internal/win32/clipboard_windows.go :: WindowsBridge.CopySelection`
  * `internal/win32/clipboard_windows.go :: readUnicodeTextLocked`
  * `internal/win32/input_windows.go :: WindowsBridge.ForegroundProcessName`
  * `internal/win32/autostart_windows.go :: SetAutostart`
  * `internal/singleinstance/singleinstance_windows.go :: Acquire`

### [SUBSYSTEM: LLM-Provider-Router] | Aliases: openai client, provider profiles, fallback router
> **1-Line Summary:** Standard `net/http` OpenAI-compatible chat-completions client with strict no-fluff system prompts, incompatible-text sentinel detection, connection testing, and ordered fallback.
* **Links:** `[FEATURE: Multi-Provider-Profiles]`, `[DECISION: Single-OpenAI-Compatible-Client]`
* **Code Anchors:**
  * `internal/llm/router.go :: Router.FixGrammar`
  * `internal/llm/router.go :: Router.TestConnection`
  * `internal/llm/router.go :: buildAttemptOrder`
  * `internal/llm/router.go :: Router.callProfile`

### [SUBSYSTEM: Tray-And-Localhost-UI] | Aliases: systray, embedded ui, settings server
> **1-Line Summary:** Native pure-Go Windows system tray menu with live state toggles (Active/Paused, Direct Replace/Clipboard-Only, Provider Profile switcher, Start with Windows) and a lazy `127.0.0.1` HTTP server serving embedded WCAG Light/Dark settings.
* **Links:** `[FEATURE: Tray-Quick-Controls]`, `[DECISION: Pure-Go-Tray-Plus-Localhost-UI]`
* **Code Anchors:**
  * `internal/config/store.go :: Store`
  * `internal/tray/tray_windows.go :: Tray.Run`
  * `internal/server/server.go :: SettingsServer`
  * `internal/server/server.go :: requireLoopback`
  * `internal/server/assets.go :: StaticAssets`
  * `cmd/grammar-manager/main.go :: main`

---

## Implementation Status (v1 Complete)
- **Phase 1 (Complete):** Zero-CGO Win32 OS layer (`hotkey_windows.go`, `input_windows.go`, `clipboard_windows.go`, `toast_windows.go`, `win32_stub.go`), `ParseHotkey` tests, `ERROR_TEXT_INCOMPATIBLE_WITH_REQUEST` sentinel, `TestConnection`, and mock `OSBridge` pipeline tests.
- **Phase 2 (Complete):** Thread-safe `config.Store` with subscribers, pure-Go `Shell_NotifyIconW` Windows system tray with live toggles & balloon notifications, lazy `127.0.0.1` `SettingsServer` (`/api/config`, `/api/test-provider`, `/api/health`) + loopback `Host`/`Origin` guard + tests, and `main.go` wiring.
- **Phase 3 (Complete):** Responsive WCAG AA/AAA Light & Dark settings UI in `ui/src/` with hotkey recorder, provider profile CRUD, fallback ordering, live connection tests, app blocklist chips, and system prompt editor. `internal/server/static/` holds Vite build output only.
- **Phase 4 (Complete):** Pure-Go `advapi32.dll` HKCU Run autostart manager (`autostart_windows.go`), single-instance mutex guard, CI (`ci.yml`) with portable-exe artifact upload, and tag-triggered Windows GUI release workflow (`release.yml`).
- **Post-review hardening:** Fixed a non-compiling `append` literal in `config.Store`, replaced every `uintptr` → `unsafe.Pointer` clipboard cast with bounded `RtlMoveMemory` copies (restores `go vet`), removed duplicate hand-written UI assets, added the single-instance guard, added the loopback/CSRF guard, and enabled `npm ci` with a committed lockfile.