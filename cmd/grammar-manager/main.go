package main

import (
	"context"
	"log"
	"sync"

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

	var (
		stateMu       sync.Mutex
		boundHotkey   = initialCfg.Hotkey
		lastAutostart = initialCfg.StartWithWindows
	)

	store.Subscribe(func(next config.Config) {
		stateMu.Lock()
		hotkeyChanged := next.Hotkey != "" && next.Hotkey != boundHotkey
		if hotkeyChanged {
			boundHotkey = next.Hotkey
		}
		autostartChanged := next.StartWithWindows != lastAutostart
		if autostartChanged {
			lastAutostart = next.StartWithWindows
		}
		stateMu.Unlock()

		if hotkeyChanged {
			if err := hotkeys.UpdateHotkey(next.Hotkey); err != nil {
				log.Printf("rebind hotkey %q failed: %v", next.Hotkey, err)
			}
		}
		if autostartChanged {
			if err := win32.SetAutostart(next.StartWithWindows); err != nil {
				log.Printf("set autostart=%v failed: %v", next.StartWithWindows, err)
			}
		}
	})

	if err := hotkeys.Start(initialCfg.Hotkey, func() {
		if err := runner.HandleTrigger(context.Background(), store.Get()); err != nil {
			log.Printf("pipeline trigger error: %v", err)
		}
	}); err != nil {
		log.Printf("register initial hotkey %q failed: %v", initialCfg.Hotkey, err)
	}
	defer func() {
		_ = hotkeys.Stop()
		_ = settingsServer.Close()
	}()

	var appTray *tray.Tray
	appTray = tray.New(tray.Actions{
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
		OnSelectProvider: func(name string) {
			if _, err := store.Update(func(c *config.Config) {
				c.ActiveProvider = name
			}); err != nil {
				log.Printf("save activeProvider: %v", err)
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

	if err := appTray.Run(); err != nil {
		log.Fatalf("tray exited with error: %v", err)
	}
}
