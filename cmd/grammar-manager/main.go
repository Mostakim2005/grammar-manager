package main

import (
	"fmt"
	"log"

	"github.com/Mostakim2005/grammar-manager/internal/config"
)

func main() {
	cfg, err := config.LoadOrDefault(config.DefaultPath())
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	fmt.Printf("Grammar Manager initialized (active provider: %s, direct replace: %v)\n",
		cfg.ActiveProvider, cfg.DirectReplace)
	// Phase 1-3: Wire Win32 hotkey loop, pipeline orchestrator, tray menu, and localhost settings server.
}