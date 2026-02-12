package config

  import (
      "testing"
  )

  func TestLoad(t *testing.T) {
      t.Setenv("SERVER_PORT", "9000")
      t.Setenv("JWT_SECRET", "test-secret-key-123")

      cfg, err := Load()
      if err != nil {
          t.Fatalf("Load() failed: %v", err)
      }

      if cfg.Server.Port != 9000 {
          t.Errorf("expected port 9000, got %d", cfg.Server.Port)
      }

      if cfg.Server.Host != "localhost" {
          t.Errorf("expected host localhost (default), got %s", cfg.Server.Host)
      }
  }

  func TestValidate_InvalidPort(t *testing.T) {
      cfg := &Config{
          Server: ServerConfig{Port: 99999}, // невалидный порт
      }

      err := cfg.Validate()
      if err == nil {
          t.Error("expected validation error for invalid port")
      }
  }