# Grammar Manager

Lightweight, zero-CGO Windows system-wide grammar & writing assistant written in **Go** with an embedded **TypeScript** localhost settings UI.

## Planned v1 Features
- **Pure Go System Tray Daemon:** Ultra-low idle RAM (~10-15 MB) with direct tray toggles (enable/disable hotkeys, switch active provider profile, toggle Direct Replace vs. Clipboard-Only, open Settings).
- **Direct Replace with Clipboard Restore:** Highlight text in any app -> press global hotkey -> waits for modifier release -> copies selection -> calls LLM -> pastes corrected text -> restores original clipboard.
- **Multi-Provider Profiles & Fallback:** Single OpenAI-compatible HTTP client supporting Gemini, Groq, OpenRouter, DeepSeek, and local Ollama with automatic fallback.
- **App Blocklist / Per-App Behavior:** Detects the active foreground process (e.g., WindowsTerminal.exe, Code.exe) and automatically falls back to clipboard-only instead of auto-pasting.

## Documentation
- [docs/PRODUCT.md](docs/PRODUCT.md) — Features, UX goals, and wishlist
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — System map, Mermaid flows, and planned layout
- [docs/DECISIONS_AND_TRAPS.md](docs/DECISIONS_AND_TRAPS.md) — Architectural decisions and Windows hotkey/clipboard traps

## License
PolyForm Noncommercial 1.0.0 — see [LICENSE](LICENSE).