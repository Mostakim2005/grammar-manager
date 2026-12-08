# System Architecture (`ARCHITECTURE.md`)
How `Grammar Manager` fulfills `docs/PRODUCT.md` intent: a pure-Go zero-CGO Windows tray daemon (`syscall.NewLazyDLL`) paired with an embedded TypeScript/Vite localhost settings UI (`go:embed`). *(Build and test commands live in root `AGENTS.md`.)*

## 1. System Overview & Layout
Grammar Manager runs as a single portable Windows executable (`.exe`). The Go daemon owns the system tray, Win32 global hotkeys, foreground process inspection, clipboard choreography, HKCU Run autostart, and OpenAI-compatible LLM routing. A static TypeScript/HTML settings page is embedded via Go `embed` and served lazily on `127.0.0.1` only when opened from the tray.

```text
cmd/grammar-manager/main.go        # Entrypoint: config.Store, OSBridge, HotkeyManager, tray & lazy server
internal/config/config.go          # Persisted JSON config, defaults, Clone(), and app blocklist matcher
internal/config/store.go           # Thread-safe live config.Store with atomic save & subscriber callbacks
internal/llm/router.go             # OpenAI-compatible net/http client + fallback + sentinel + TestConnection
internal/pipeline/pipeline.go      # Mutex + debounce orchestrator connecting Win32 <-> LLM
internal/win32/win32.go            # OSBridge & HotkeyListener interfaces + cross-platform ParseHotkey
internal/win32/*_windows.go        # Zero-CGO Win32 syscalls (hotkey, input, clipboard, popup, toast, autostart)
internal/win32/*_stub.go           # Non-Windows stubs for cross-platform compilation & tests
internal/singleinstance/           # Named-mutex guard so only one daemon instance runs
internal/tray/tray.go              # System tray Actions interface
internal/tray/tray_windows.go      # Pure-Go Shell_NotifyIconW + popup menu + balloon notifications
internal/server/server.go          # Lazy 127.0.0.1 HTTP server + /api/config + /api/test-provider + /api/health
internal/server/static/            # Vite build output embedded via go:embed (never hand-edited)
ui/                                # Vanilla TypeScript + Vite settings frontend source
```

---

## 2. Core Subsystems & Flows

### Hotkey -> Clipboard -> LLM Pipeline
* **Overview:** Pressing the global hotkey uses `TryLock()` to drop overlapping triggers within the pipeline/debounce window, waits for physical modifier keys to release, captures the foreground HWND and executable name, snapshots any existing clipboard text, copies highlighted text using clipboard sequence polling, optionally shows a native Win32 cursor/caret preset popup (`SelectPresetPopup`), routes through the active OpenAI-compatible profile (with automatic fallback), refocuses/verifies the original HWND before auto-pasting, and restores prior text or keeps the fixed text on the clipboard on focus drift, blocklisted apps, or Clipboard-Only mode.
* **Code Anchors:**
  * `internal/pipeline/pipeline.go :: Runner.HandleTrigger`
  * `internal/config/config.go :: Config.IsBlocklisted`
  * `internal/win32/popup_windows.go :: WindowsBridge.SelectPresetPopup`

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
```

### Win32 Input, Clipboard, Popup & Window Layer
* **Overview:** Zero-CGO Win32 wrapper using `syscall.NewLazyDLL` for `RegisterHotKey`, `GetAsyncKeyState`, `SendInput`, thread-pinned clipboard APIs, native cursor/caret popup menu (`TrackPopupMenuEx`), foreground HWND tracking/refocus, and HKCU Run autostart.
* **Code Anchors:**
  * `internal/win32/win32.go :: OSBridge`
  * `internal/win32/hotkey_windows.go :: HotkeyManager`
  * `internal/win32/input_windows.go :: WindowsBridge.WaitModifiersReleased`
  * `internal/win32/input_windows.go :: WindowsBridge.ForegroundWindow`
  * `internal/win32/input_windows.go :: WindowsBridge.FocusWindow`
  * `internal/win32/input_windows.go :: WindowsBridge.ForegroundProcessName`
  * `internal/win32/clipboard_windows.go :: WindowsBridge.CopySelection`
  * `internal/win32/clipboard_windows.go :: readUnicodeTextLocked`
  * `internal/win32/popup_windows.go :: WindowsBridge.SelectPresetPopup`
  * `internal/win32/autostart_windows.go :: SetAutostart`
  * `internal/singleinstance/singleinstance_windows.go :: Acquire`

### LLM Provider Router
* **Overview:** Standard `net/http` OpenAI-compatible chat-completions client with strict no-fluff system prompts, incompatible-text sentinel detection, connection testing, and ordered fallback.
* **Code Anchors:**
  * `internal/llm/router.go :: Router.FixGrammar`
  * `internal/llm/router.go :: Router.TestConnection`
  * `internal/llm/router.go :: buildAttemptOrder`
  * `internal/llm/router.go :: Router.callProfile`

### Tray & Lazy Localhost UI
* **Overview:** Native pure-Go Windows system tray menu with live state toggles (`Active/Paused`, `Direct Replace/Clipboard-Only`, `Show Preset Popup on Hotkey`, `Active Preset`, `Active Provider`, `Start with Windows`), `TaskbarCreated` recovery, and a lazy `127.0.0.1` HTTP server guarded by per-session `X-GM-Token`, API key redaction, and strict CSP serving embedded WCAG Light/Dark settings from `ui/src/`.
* **Code Anchors:**
  * `internal/config/store.go :: Store`
  * `internal/tray/tray_windows.go :: Tray.Run`
  * `internal/tray/tray_windows.go :: Tray.UpdateTooltip`
  * `internal/server/server.go :: SettingsServer`
  * `internal/server/server.go :: SettingsServer.Token`
  * `internal/server/server.go :: requireLoopback`
  * `internal/server/assets.go :: StaticAssets`
  * `cmd/grammar-manager/main.go :: main`
