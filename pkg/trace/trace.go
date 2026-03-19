package trace

import (
	"context"

	"github.com/therenotomorrow/ex"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

const (
	ErrInvalidConfig  ex.Error = "invalid config"
	ErrMissingAddress ex.Error = "missing address"
	ErrMissingService ex.Error = "missing service"
)

type Option func(c *Config)

func WithEndpoint(endpoint string) Option {
	return func(c *Config) {
		c.endpoint = endpoint
	}
}

type Config struct {
	endpoint string
	Service  string
	Address  string
}

func (c Config) Validate() error {
	if c.Address == "" {
		return ErrMissingAddress
	}

	if c.Service == "" {
		return ErrMissingService
	}

	return nil
}

func (c Config) defaults() Config {
	if c.endpoint == "" {
		c.endpoint = c.Address + "/jaeger-api/api/traces"
	}

	return c
}

type TracerProvider = trace.TracerProvider

func New(config Config, options ...Option) (*TracerProvider, error) {
	err := config.Validate()
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	for _, option := range options {
		option(&config)
	}

	config = config.defaults()

	exp, err := otlptracehttp.New(context.Background(), otlptracehttp.WithEndpointURL(config.endpoint))
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	provider := trace.NewTracerProvider(
		trace.WithSyncer(exp),
		trace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(config.Service),
		)),
	)
	propagator := propagation.TraceContext{}

	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagator)

	return provider, nil
}
