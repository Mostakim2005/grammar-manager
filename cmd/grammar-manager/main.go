package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Mostakim2005/grammar-manager/internal/config"
	"github.com/Mostakim2005/grammar-manager/internal/llm"
	"github.com/Mostakim2005/grammar-manager/internal/pipeline"
	"github.com/Mostakim2005/grammar-manager/internal/server"
	"github.com/Mostakim2005/grammar-manager/internal/singleinstance"
	"github.com/Mostakim2005/grammar-manager/internal/tray"
	"github.com/Mostakim2005/grammar-manager/internal/win32"
)

func main() {
	guard, first, err := singleinstance.Acquire()
	if err != nil {
		log.Printf("single-instance check failed: %v", err)
	} else if !first {
		log.Print("Grammar Manager is already running; exiting.")
		return
	}
	if guard != nil {
		defer func() { _ = guard.Release() }()
	}

	cfgPath := config.DefaultPath()
	initialCfg, err := config.LoadOrDefault(cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if enabled, err := win32.IsAutostartEnabled(); err == nil {
		initialCfg.StartWithWindows = enabled
	}

	store := config.NewStore(cfgPath, initialCfg)
	router := &llm.Router{}
	osBridge := win32.NewWindowsBridge()
	runner := &pipeline.Runner{
		OS:     osBridge,
		Router: router,
	}
	settingsServer := server.NewSettingsServer(store, router)
	hotkeys := win32.NewHotkeyManager()

	appTray := tray.New(tray.Actions{
		GetConfig: store.Get,
		OnToggleEnabled: func(enabled bool) {
			if _, err := store.Update(func(c *config.Config) {
				c.Enabled = enabled
			}); err != nil {
				log.Printf("save enabled toggle: %v", err)
			}
		},
		OnToggleDirectReplace: func(direct bool) {
			if _, err := store.Update(func(c *config.Config) {
				c.DirectReplace = direct
			}); err != nil {
				log.Printf("save directReplace toggle: %v", err)
			}
		},
		OnTogglePresetPopup: func(enabled bool) {
			if _, err := store.Update(func(c *config.Config) {
				c.ShowPresetPopup = enabled
			}); err != nil {
				log.Printf("save showPresetPopup toggle: %v", err)
			}
		},
		OnSelectProvider: func(name string) {
			if _, err := store.Update(func(c *config.Config) {
				c.ActiveProvider = name
			}); err != nil {
				log.Printf("save activeProvider: %v", err)
			}
		},
		OnSelectPreset: func(name string) {
			if _, err := store.Update(func(c *config.Config) {
				c.ActivePreset = name
			}); err != nil {
				log.Printf("save activePreset: %v", err)
			}
		},
		OnToggleAutostart: func(enabled bool) {
			if _, err := store.Update(func(c *config.Config) {
				c.StartWithWindows = enabled
			}); err != nil {
				log.Printf("save startWithWindows: %v", err)
			}
		},
		OnOpenSettings: func() {
			url, err := settingsServer.EnsureStarted()
			if err != nil {
				log.Printf("start settings server: %v", err)
				return
			}
			if err := win32.OpenBrowser(url); err != nil {
				log.Printf("open browser (%s): %v", url, err)
			}
		},
		OnQuit: func() {
			_ = hotkeys.Stop()
			_ = settingsServer.Close()
		},
	})
	osBridge.Notifier = appTray.ShowBalloon
	osBridge.OwnerHWND = appTray.HWND

	var (
		stateMu       sync.Mutex
		boundHotkey   = initialCfg.Hotkey
		lastAutostart = initialCfg.StartWithWindows
	)

	store.Subscribe(func(next config.Config) {
		stateMu.Lock()
		hotkeyChanged := next.Hotkey != "" && next.Hotkey != boundHotkey
		autostartChanged := next.StartWithWindows != lastAutostart
		stateMu.Unlock()

		if hotkeyChanged {
			if err := hotkeys.UpdateHotkey(next.Hotkey); err != nil {
				log.Printf("rebind hotkey %q failed: %v", next.Hotkey, err)
				_ = appTray.ShowBalloon("Grammar Manager", "Could not bind hotkey "+next.Hotkey+": "+err.Error())
			} else {
				stateMu.Lock()
				boundHotkey = next.Hotkey
				stateMu.Unlock()
			}
		}
		if autostartChanged {
			if err := win32.SetAutostart(next.StartWithWindows); err != nil {
				log.Printf("set autostart=%v failed: %v", next.StartWithWindows, err)
				_ = appTray.ShowBalloon("Grammar Manager", "Could not update Start with Windows: "+err.Error())
			} else {
				stateMu.Lock()
				lastAutostart = next.StartWithWindows
				stateMu.Unlock()
			}
		}
		_ = appTray.UpdateTooltip(next)
	})

	startErr := hotkeys.Start(initialCfg.Hotkey, func() {
		if err := runner.HandleTrigger(context.Background(), store.Get()); err != nil {
			log.Printf("pipeline trigger error: %v", err)
		}
	})
	if startErr != nil {
		log.Printf("register initial hotkey %q failed: %v", initialCfg.Hotkey, startErr)
		stateMu.Lock()
		boundHotkey = ""
		stateMu.Unlock()
		go func(hk string, errMsg string) {
			for i := 0; i < 60; i++ {
				if appTray.HWND() != 0 {
					_ = appTray.ShowBalloon("Grammar Manager", "Could not bind hotkey "+hk+" ("+errMsg+"). Open Settings to choose another.")
					return
				}
				time.Sleep(50 * time.Millisecond)
			}
		}(initialCfg.Hotkey, startErr.Error())
	}
	defer func() {
		_ = hotkeys.Stop()
		_ = settingsServer.Close()
	}()

	if err := appTray.Run(); err != nil {
		log.Fatalf("tray exited with error: %v", err)
	}
}
