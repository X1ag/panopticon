package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/X1ag/panopticon/config"
	"github.com/X1ag/panopticon/internal/auth"
	"github.com/X1ag/panopticon/internal/handlers"
	"github.com/X1ag/panopticon/internal/logger"
	"github.com/X1ag/panopticon/internal/redis"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Printf("No .env file. Use default values. error: %v \n", err)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v \n", err)
		os.Exit(1)
	}

	log := logger.NewLogger(cfg.Logger.Level)

	redisClient, err := redis.NewClient(cfg.Redis.Address())
	if err != nil {
		log.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/login", handlers.LoginHandler(cfg, redisClient))
	r.Post("/refresh", handlers.RefreshHandler(cfg, redisClient))

	r.Group(func(r chi.Router) {
		r.Use(auth.AuthMiddleware(cfg.Auth.JWTSecret))
		r.Post("/increment", handlers.IncrementHandler(cfg, redisClient))
		r.Post("/logout", handlers.LogoutHandler(cfg, redisClient))
	})
	
	log.Info("application started", 
	"server_host", cfg.Server.Host,
	"server_port", cfg.Server.Port)

	log.Info("server starting",
	"host", cfg.Server.Host, 
	"port", cfg.Server.Port)

	log.Info("connections", 
	"redis", cfg.Redis.Address(), 
	"kafka", cfg.Kafka.Brokers)

	addr := cfg.Server.Host + ":" + cfg.Server.Port
	http.ListenAndServe(addr, r)
}
