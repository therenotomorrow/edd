package slog

import (
	"io"
	"log/slog"
)

const (
	TypeUnknown Type = "unknown"

	TypeJSON Type = "json"
	TypeText Type = "text"
)

var types = map[string]Type{
	"unknown": TypeUnknown,
	"json":    TypeJSON,
	"text":    TypeText,
}

type Type string

func NewType(raw string) Type {
	t, ok := types[raw]
	if !ok {
		return TypeUnknown
	}

	return t
}

func (t Type) String() string {
	return string(t)
}

func (t Type) IsUnknown() bool {
	return t == TypeUnknown
}

type Config struct {
	writer io.Writer
	lType  Type
	debug  bool
}

func (c Config) Level() slog.Level {
	if c.debug {
		return slog.LevelDebug
	}

	return slog.LevelInfo
}

func (c Config) Handler() slog.Handler {
	handler := slog.Handler(nil)
	options := &slog.HandlerOptions{
		AddSource:   false,
		Level:       c.Level(),
		ReplaceAttr: nil,
	}

	switch c.lType {
	case TypeJSON:
		handler = slog.NewJSONHandler(c.writer, options)
	case TypeText:
		handler = slog.NewTextHandler(c.writer, options)
	case TypeUnknown:
		handler = slog.DiscardHandler
	}

	return handler
}

type Option func(c *Config)

func WithType(t string) Option {
	return func(c *Config) {
		c.lType = NewType(t)
	}
}

func WithDebug() Option {
	return func(c *Config) {
		c.debug = true
	}
}
