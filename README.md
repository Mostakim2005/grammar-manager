# Grammar Manager

Lightweight, zero-CGO, zero-dependency Windows system-wide grammar & writing assistant written in **Go** with an embedded **TypeScript** localhost settings UI.

## v1 Features
- **Pure Go System Tray Daemon:** Ultra-low idle RAM (~10-15 MB) with direct tray toggles (enable/disable hotkeys, switch active provider profile, toggle Direct Replace vs. Clipboard-Only, toggle Start with Windows, open Settings).
- **Direct Replace with Clipboard Restore:** Highlight text in any app -> press global hotkey -> waits for modifier release -> copies selection via clipboard sequence polling -> calls LLM -> pastes corrected text -> restores original clipboard.
- **Multi-Provider Profiles & Fallback:** Single OpenAI-compatible HTTP client supporting Gemini, Groq, OpenRouter, DeepSeek, and local Ollama with automatic fallback and live connection testing.
- **App Blocklist / Per-App Behavior:** Detects the active foreground process (e.g., `WindowsTerminal.exe`, `Code.exe`) and automatically falls back to clipboard-only with a Windows tray notification instead of auto-pasting.

## Build & Run
```powershell
# Optional: rebuild embedded UI from TypeScript source
cd ui && npm install && npm run build && cd ..

# Run unit tests
go test -v ./...

# Build windowless Windows executable
go build -ldflags="-H=windowsgui -s -w" -o grammar-manager.exe ./cmd/grammar-manager
```

## Documentation
- [docs/PRODUCT.md](docs/PRODUCT.md) — Features, UX goals, and wishlist
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — System map, Mermaid flows, and implemented layout
- [docs/DECISIONS_AND_TRAPS.md](docs/DECISIONS_AND_TRAPS.md) — Architectural decisions and Windows hotkey/clipboard traps

## License
PolyForm Noncommercial 1.0.0 — see [LICENSE](LICENSE).