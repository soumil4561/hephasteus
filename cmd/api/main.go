package main

import (
	"hephaestus/internal/config"
)

func main() {
	//1. first load up the config
	cfg := config.Load()

	//2. get new application instance
	app := NewApp(cfg)

	// Start application
	if err := app.Start(); err != nil {
		app.logger.Error("Application startup failed", "error", err)
	}
}
