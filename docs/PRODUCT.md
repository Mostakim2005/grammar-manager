# Grammar Manager — Product Specification

## Vision & UX Feel
Grammar Manager is a razor-thin, invisible-until-needed Windows utility (~10-15 MB idle RAM). Highlight text anywhere, press a global hotkey, and get clean grammar-corrected text in place—while keeping full control over provider profiles, auto-paste behavior, and per-app safety right from the system tray or an on-demand localhost settings page.

---

## Active Features (v1)

### [FEATURE: System-Wide-Grammar-Fix] | Aliases: grammar fix, hotkey rewrite, direct replace, clipboard restore
> **1-Line Summary:** Highlight text in any Windows app, trigger a global hotkey, replace it in place with LLM-corrected text, and restore the original clipboard.
* **Links:** [FLOW: Hotkey-Clipboard-Pipeline], [TRAP: Modifier-Key-Release-Timing], [TRAP: Clipboard-Rich-Format-Preservation]
* **Verified By:** *(Pending Go test implementation)*

### [FEATURE: Tray-Quick-Controls] | Aliases: system tray, tray toggles, quick settings, localhost UI
> **1-Line Summary:** Pure-Go Windows system tray icon with instant toggles (enable/disable hotkeys, switch active provider profile, toggle Direct Replace vs. Clipboard-Only) plus a button to open the embedded TypeScript settings UI on localhost.
* **Links:** [SUBSYSTEM: Tray-And-Localhost-UI]
* **Verified By:** *(Pending Go test implementation)*

### [FEATURE: Multi-Provider-Profiles] | Aliases: openai compatible, gemini, groq, openrouter, deepseek, ollama, fallback
> **1-Line Summary:** Single OpenAI-compatible HTTP client supporting multiple named provider profiles (cloud or local Ollama) with ordered automatic fallback on error or timeout.
* **Links:** [SUBSYSTEM: LLM-Provider-Router], [DECISION: Single-OpenAI-Compatible-Client]
* **Verified By:** *(Pending Go test implementation)*

### [FEATURE: App-Blocklist-Per-App-Mode] | Aliases: app blocklist, foreground window, terminal safety, clipboard only fallback
> **1-Line Summary:** Inspects the active foreground executable (e.g., WindowsTerminal.exe, Code.exe) and automatically falls back to Clipboard-Only + toast notification instead of simulating Ctrl+V.
* **Links:** [FLOW: Hotkey-Clipboard-Pipeline], [SUBSYSTEM: Win32-Input-And-Window]
* **Verified By:** *(Pending Go test implementation)*

---

## Wishlist (Deferred Beyond v1)

### [WISHLIST: Voice-Dictation-Cleanup-Preset] | Aliases: voice dictation, speech to text cleanup
> **1-Line Summary:** Dedicated preset/hotkey tuned to fix speech-to-text phonetic slips, repeated words, and missing punctuation without altering meaning.
* **Links:** [FEATURE: System-Wide-Grammar-Fix]

### [WISHLIST: Multiple-Tone-Presets] | Aliases: tone presets, formal, casual, concise
> **1-Line Summary:** Additional rewrite modes (Formal, Concise, Casual) triggerable via separate hotkeys or tray selection.
* **Links:** [FEATURE: Tray-Quick-Controls]

### [WISHLIST: Local-History-And-Undo] | Aliases: rewrite history, undo log, sqlite history
> **1-Line Summary:** Local log of original -> corrected pairs searchable in the localhost UI with one-click copy.
* **Links:** [SUBSYSTEM: Tray-And-Localhost-UI]

### [WISHLIST: Wails-Floating-Overlay] | Aliases: wails v3, floating bar, diff view
> **1-Line Summary:** Optional cursor-adjacent floating overlay with side-by-side diff view layered on top of the Go core if needed later.
* **Links:** [DECISION: Pure-Go-Tray-Plus-Localhost-UI]
"@, System.Text.UTF8Encoding)

# 7. docs/ARCHITECTURE.md
[System.IO.File]::WriteAllText("C:\Users\kazir\Documents\Agentic Harness\Grammar Manager\docs\ARCHITECTURE.md", @"
# Grammar Manager — Architecture

## System Overview
Grammar Manager runs as a single zero-CGO Windows executable (.exe). The Go daemon owns the system tray, Win32 global hotkeys, foreground process inspection, clipboard choreography, and OpenAI-compatible LLM routing. A static TypeScript/HTML settings page is embedded via Go embed and served on 127.0.0.1 only when opened from the tray.

### [FLOW: Hotkey-Clipboard-Pipeline] | Aliases: text capture, clipboard flow, rewrite pipeline
> **1-Line Summary:** End-to-end flow from global hotkey press to foreground app check, clipboard-safe copy, LLM rewrite with fallback, and paste or clipboard-only output.
* **Links:** [FEATURE: System-Wide-Grammar-Fix], [FEATURE: App-Blocklist-Per-App-Mode], [TRAP: Modifier-Key-Release-Timing]

`mermaid
flowchart TD
    classDef trigger fill:#1e3a5f,stroke:#60a5fa,color:#f8fafc
    classDef win32 fill:#3b2f1e,stroke:#f59e0b,color:#fef3c7
    classDef llm fill:#1e3a2f,stroke:#34d399,color:#ecfdf5
    classDef ui fill:#3b1e4a,stroke:#c084fc,color:#faf5ff

    HK["Global Hotkey Pressed"]:::trigger --> WAIT["Wait for Modifier Key-Up"]:::win32
    WAIT --> FG["Check Foreground Process (.exe)"]:::win32
    FG --> SAVE["Snapshot Current Clipboard"]:::win32
    SAVE --> COPY["Simulate Ctrl+C & Read Selection"]:::win32
    COPY --> ROUTE["LLM Router: Primary Profile"]:::llm
    ROUTE -- "Success" --> MODE{"Blocklisted App or Clipboard-Only?"}:::win32
    ROUTE -- "Error / Timeout" --> FALLBACK["Try Next Fallback Profile"]:::llm
    FALLBACK --> MODE
    MODE -- "No (Direct Replace)" --> PASTE["Write Result -> Simulate Ctrl+V -> Restore Clipboard"]:::win32
    MODE -- "Yes (Safe Mode)" --> CLIP["Keep Result on Clipboard -> Windows Toast"]:::ui

    subgraph Legend
        L1["Trigger"]:::trigger
        L2["Win32 OS Layer"]:::win32
        L3["LLM Router"]:::llm
        L4["Tray / Toast UI"]:::ui
    end
`

**Walkthrough:** Pressing the global hotkey waits for physical modifier keys to release, checks whether the active window is on the auto-paste blocklist, snapshots the clipboard, copies the highlighted text, sends it through the active OpenAI-compatible provider (with automatic fallback), and either pastes in place + restores the clipboard or leaves the result on the clipboard with a Windows toast notification.

---

### [SUBSYSTEM: Win32-Input-And-Window] | Aliases: win32 syscalls, hotkey, sendinput, foreground window
> **1-Line Summary:** Zero-CGO Win32 wrapper using golang.org/x/sys/windows for RegisterHotKey, GetAsyncKeyState, SendInput, clipboard APIs, and GetForegroundWindow -> process name resolution.
* **Links:** [FLOW: Hotkey-Clipboard-Pipeline], [TRAP: Modifier-Key-Release-Timing]

### [SUBSYSTEM: LLM-Provider-Router] | Aliases: openai client, provider profiles, fallback router
> **1-Line Summary:** Standard 
et/http OpenAI-compatible chat-completions client with strict no-fluff system prompts, configurable timeout, and ordered fallback across user-defined provider profiles.
* **Links:** [FEATURE: Multi-Provider-Profiles], [DECISION: Single-OpenAI-Compatible-Client]

### [SUBSYSTEM: Tray-And-Localhost-UI] | Aliases: systray, embedded ui, settings server
> **1-Line Summary:** Native Windows system tray menu with live state toggles (Active/Paused, Direct Replace/Clipboard-Only, Provider Profile switcher) and an on-demand localhost HTTP server serving embedded TypeScript/HTML settings.
* **Links:** [FEATURE: Tray-Quick-Controls], [DECISION: Pure-Go-Tray-Plus-Localhost-UI]
"@, System.Text.UTF8Encoding)

# 8. docs/DECISIONS_AND_TRAPS.md
[System.IO.File]::WriteAllText("C:\Users\kazir\Documents\Agentic Harness\Grammar Manager\docs\DECISIONS_AND_TRAPS.md", @"
# Grammar Manager — Decisions & Traps

## Architectural Decisions

### [DECISION: Pure-Go-Tray-Plus-Localhost-UI] | Aliases: path a, no wails v1, zero cgo
> **1-Line Summary:** [DECIDED BY: HUMAN] Build v1 as a pure-Go zero-CGO Windows tray daemon with live tray toggles and an embedded TypeScript localhost settings UI instead of forking Python/PySide6 (WritingTools) or starting with Wails v3.
* **Links:** [FEATURE: Tray-Quick-Controls], [WISHLIST: Wails-Floating-Overlay]
* **Rationale:** Keeps idle RAM at ~10-15 MB, produces a single fast-compiling Windows .exe in GitHub Actions without MinGW/CGO, and leaves the Go core cleanly decoupled if a Wails v3 overlay is ever added later.

### [DECISION: Single-OpenAI-Compatible-Client] | Aliases: openai api, multi provider
> **1-Line Summary:** [DECIDED BY: HUMAN] Use one OpenAI-compatible HTTP client with named provider profiles and fallback rather than separate per-vendor SDKs.
* **Links:** [FEATURE: Multi-Provider-Profiles], [SUBSYSTEM: LLM-Provider-Router]
* **Rationale:** Gemini, Groq, OpenRouter, DeepSeek, and local Ollama all expose OpenAI-compatible /chat/completions endpoints.

---

## Engineering Traps

### [TRAP: Modifier-Key-Release-Timing] | Aliases: hotkey misfire, stuck ctrl, sendinput timing
> **1-Line Summary:** Simulating Ctrl+C while the user's fingers are still holding hotkey modifiers (Ctrl/Alt/Shift) causes Windows to misfire or type stray characters.
* **Links:** [FLOW: Hotkey-Clipboard-Pipeline], [SUBSYSTEM: Win32-Input-And-Window]
* **Rule:** Poll GetAsyncKeyState until modifier keys are released (with a short safety timeout/delay of ~50-100ms) before dispatching SendInput for Ctrl+C or Ctrl+V.

### [TRAP: Clipboard-Rich-Format-Preservation] | Aliases: clipboard wipe, restore clipboard
> **1-Line Summary:** Overwriting the clipboard during Ctrl+C / Ctrl+V wipes the user's previously copied content unless snapshotted and restored after paste completes.
* **Links:** [FEATURE: System-Wide-Grammar-Fix], [FLOW: Hotkey-Clipboard-Pipeline]
* **Rule:** Snapshot CF_UNICODETEXT before simulating Ctrl+C, wait briefly (~100-150ms) after simulating Ctrl+V so the target app finishes reading the pasted text, and then restore the original clipboard content.