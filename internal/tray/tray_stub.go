//go:build !windows

package tray

import (
	"errors"

	"github.com/Mostakim2005/grammar-manager/internal/config"
)

// Tray is a non-Windows stub so cross-platform builds and tests compile cleanly.
type Tray struct {
	actions Actions
}

func New(actions Actions) *Tray                   { return &Tray{actions: actions} }
func (t *Tray) Run() error                        { return errors.New("system tray is only supported on Windows") }
func (t *Tray) ShowBalloon(string, string) error  { return nil }
func (t *Tray) HWND() uintptr                     { return 0 }
func (t *Tray) UpdateTooltip(config.Config) error { return nil }
func (t *Tray) Quit()                             {}
