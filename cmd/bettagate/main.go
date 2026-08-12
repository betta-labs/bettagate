package main

import (
	"log"

	"github.com/betta-labs/bettagate/internal/app"
	"github.com/betta-labs/bettagate/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("failed to initialize application: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("application run error: %v", err)
	}
}
