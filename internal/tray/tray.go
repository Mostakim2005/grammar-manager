package tray

import "github.com/Mostakim2005/grammar-manager/internal/config"

// Actions defines callbacks triggered directly from the Windows system tray menu.
type Actions struct {
	GetConfig             func() config.Config
	OnToggleEnabled       func(enabled bool)
	OnToggleDirectReplace func(directReplace bool)
	OnTogglePresetPopup   func(enabled bool)
	OnSelectProvider      func(name string)
	OnSelectPreset        func(name string)
	OnToggleAutostart     func(enabled bool)
	OnOpenSettings        func()
	OnQuit                func()
}
