package pubsub

import (
	"github.com/therenotomorrow/ex"
)

const (
	ErrInvalidConfig          ex.Error = "invalid config"
	ErrMissingEventsTopic     ex.Error = "missing events topic"
	ErrMissingEventsInternal  ex.Error = "missing events internal"
	ErrMissingCommandsTopic   ex.Error = "missing commands topic"
	ErrMissingOutboxForwarder ex.Error = "missing outbox forwarder"
)

type EventsTopicsConfig struct {
	Topic    string
	Internal string
}

func (c EventsTopicsConfig) Validate() error {
	if c.Topic == "" {
		return ErrMissingEventsTopic
	}

	if c.Internal == "" {
		return ErrMissingEventsInternal
	}

	return nil
}

type CommandsTopicsConfig struct {
	Topic string
}

func (c CommandsTopicsConfig) Validate() error {
	if c.Topic == "" {
		return ErrMissingCommandsTopic
	}

	return nil
}

type OutboxTopicsConfig struct {
	Topic string
}

func (c OutboxTopicsConfig) Validate() error {
	if c.Topic == "" {
		return ErrMissingOutboxForwarder
	}

	return nil
}

type Config struct {
	Outbox   OutboxTopicsConfig
	Events   EventsTopicsConfig
	Commands CommandsTopicsConfig
}

func (c Config) Validate() error {
	err := c.Events.Validate()
	if err != nil {
		return err
	}

	err = c.Commands.Validate()
	if err != nil {
		return err
	}

	return c.Outbox.Validate()
}
