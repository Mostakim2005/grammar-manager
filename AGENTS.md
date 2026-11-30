# Grammar Manager — Project Instructions

- **Project:** Grammar Manager (https://github.com/Mostakim2005/grammar-manager)
- **Stack:** Pure Go (zero-CGO Win32 syscalls via golang.org/x/sys/windows + tray daemon) + embedded TypeScript/HTML localhost UI (embed)
- **Verification Mode:** GitHub-First (.github/workflows/ci.yml — doc/UTF-8 checks active now; Go/TS build stages activate once go.mod / ui/ are added)
- **Layout:**
  - docs/ — PRODUCT.md, ARCHITECTURE.md, DECISIONS_AND_TRAPS.md
  - eference/WritingTools/ — Local-only gitignored clone of 	heJayTea/WritingTools (for inspecting Windows_and_Linux/WritingToolApp.py edge cases)
- **Key Traps:**
  - [TRAP: Modifier-Key-Release-Timing] — Always wait for physical modifier keys (Ctrl/Alt/Shift) to release before simulating Ctrl+C / Ctrl+V.
  - [TRAP: Clipboard-Rich-Format-Preservation] — Preserve existing clipboard safely before simulated copy and restore afterward.