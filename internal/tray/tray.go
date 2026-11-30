package tray

// Actions defines callbacks triggered directly from the Windows system tray menu.
type Actions struct {
	OnToggleEnabled       func(enabled bool)
	OnToggleDirectReplace func(directReplace bool)
	OnSelectProvider      func(name string)
	OnOpenSettings        func()
	OnQuit                func()
}

// Phase 2: Wire pure-Go zero-CGO systray menu (Active toggle, Direct Replace vs. Clipboard-Only,
// Provider Profile radio items, Open Settings on localhost, Quit).