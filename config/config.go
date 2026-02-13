package config

import (
    "fmt"
    "time"
    
    "github.com/caarlos0/env/v10"
)

type Config struct {
    Server ServerConfig
    Redis  RedisConfig
    Kafka  KafkaConfig
    Auth   AuthConfig
		Logger LoggerConfig
}

type LoggerConfig struct {
		Level string `env:"LOG_LEVEL" envDefault:"INFO"`	
}

type ServerConfig struct {
    Host string `env:"SERVER_HOST" envDefault:"localhost"`
    Port string `env:"SERVER_PORT" envDefault:"8080"`
}

type RedisConfig struct {
    Host string `env:"REDIS_HOST" envDefault:"localhost"`
    Port string `env:"REDIS_PORT" envDefault:"6379"`
}

func (r RedisConfig) Address() string {
    return fmt.Sprintf("%s:%s", r.Host, r.Port)
}

type KafkaConfig struct {
    Brokers []string `env:"KAFKA_BROKERS" envSeparator:"," envDefault:"localhost:9092"`
    Topic   string   `env:"KAFKA_TOPIC" envDefault:"events"`
    GroupID string   `env:"KAFKA_GROUP_ID" envDefault:"panopticon-consumers"`
}

type AuthConfig struct {
    JWTSecret     string        `env:"JWT_SECRET" envDefault:"change-this-secret"`
    AccessExpiry  time.Duration `env:"ACCESS_EXPIRY" envDefault:"15m"`
    RefreshExpiry time.Duration `env:"REFRESH_EXPIRY" envDefault:"168h"` 
}

func Load() (*Config, error) {
    cfg := &Config{}
    if err := env.Parse(cfg); err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }
    return cfg, nil
}
