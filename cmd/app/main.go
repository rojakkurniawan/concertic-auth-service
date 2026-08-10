package main

import (
	"log"

	"github.com/rojakkurniawan/concertic-auth-service/config"
	"github.com/rojakkurniawan/concertic-auth-service/internal/app"
)

func main() {
	// Configuration
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Run
	app.Run(cfg)
}
