package slog

import (
	"log/slog"
	"os"
)

type Logger = slog.Logger

func New(options ...Option) *Logger {
	config := Config{
		writer: os.Stdout,
		lType:  TypeJSON,
		debug:  false,
	}

	for _, option := range options {
		option(&config)
	}

	logger := slog.New(config.Handler())
	slog.SetDefault(logger)

	return logger
}
