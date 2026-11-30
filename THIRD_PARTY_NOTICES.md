# Third-Party Notices

## Ships inside the app

**Go runtime modules:** none. Grammar Manager uses only the Go standard library
(`syscall.NewLazyDLL`) for every Win32 call — hotkeys, clipboard, `SendInput`,
`Shell_NotifyIconW` tray, and HKCU Run autostart. There is no `go.sum`.

**Frontend build dependencies (bundled into the compiled assets):** none.
The TypeScript source is compiled by Vite into plain JS/CSS with no runtime
framework, so the shipped `internal/server/static/` assets contain no
third-party runtime code.

## Build / test only — not shipped
- Vite 6 and TypeScript 5 (MIT) — bundled by `vite build` into static JS/CSS, then discarded with `node_modules`.
- Reference inspiration (not bundled): [theJayTea/WritingTools](https://github.com/theJayTea/WritingTools) (GPL-3.0) — studied for Windows modifier-release timing, clipboard restoration, and strict system-prompt concepts. Grammar Manager is written from scratch in Go and contains no WritingTools code.
