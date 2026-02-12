package logger

import (
	"log/slog"
	"os"
	"strings"
)

func New(lev string) *slog.Logger {
	var level slog.Level
	switch strings.ToUpper(lev) {
	case "DEBUG": 
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "ERROR":
		level = slog.LevelError
	case "WARN": 
		level = slog.LevelDebug
	default: 
		level = slog.LevelInfo
	}

	logger := slog.HandlerOptions{
		Level: level,
	}
	jsonLogger := slog.NewJSONHandler(os.Stdout, &logger)

	return slog.New(jsonLogger)
} 