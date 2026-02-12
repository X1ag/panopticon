package main

import (
	"fmt"
	"os"

	"github.com/X1ag/panopticon/config"
	"github.com/X1ag/panopticon/internal/logger"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v \n", err)
		os.Exit(1)	
	}

	log := logger.New(cfg.Logger.Level)

	log.Info("application started", 
	"server_host", cfg.Server.Host,
	"server_port", cfg.Server.Port)
}
