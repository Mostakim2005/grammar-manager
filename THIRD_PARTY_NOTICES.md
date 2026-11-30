# Third-Party Notices

## Ships inside the app

**Go runtime modules:** none. Grammar Manager uses only the Go standard library
(`syscall.NewLazyDLL`) for every Win32 call — hotkeys, clipboard, `SendInput`,
`Shell_NotifyIconW` tray, and HKCU Run autostart. There is no `go.sum`.

**Frontend runtime code:** none. The TypeScript source is compiled by Vite into
plain JS/CSS with no runtime framework, so the shipped `internal/server/static/`
assets contain no third-party runtime code.

**Source code of other projects:** none. No third-party source is vendored,
copied, or bundled anywhere in this repository or its release artifacts. The
rewrite presets in `internal/config/config.go` are original text.

## Build / test only — not shipped
- Vite 6 and TypeScript 5 (MIT) — used by `vite build`, then discarded with `node_modules`.
- [theJayTea/WritingTools](https://github.com/theJayTea/WritingTools) (GPL-3.0) — consulted for behavioural concepts only (modifier-release timing, clipboard restore, per-app safety). No WritingTools code is present in this repository.
