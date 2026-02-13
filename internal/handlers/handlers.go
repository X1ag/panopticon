package handlers

import (
	"net/http"

	"github.com/X1ag/panopticon/config"
	"github.com/X1ag/panopticon/internal/redis"
)

func LoginHandler(cfg *config.Config, redisClient *redis.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Login handler - TODO"))
    }
}

func RefreshHandler(cfg *config.Config, redisClient *redis.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Login handler - TODO"))
    }
}

func LogoutHandler(cfg *config.Config, redisClient *redis.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Login handler - TODO"))
    }
}

func IncrementHandler(cfg *config.Config, redisClient *redis.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Login handler - TODO"))
    }
}