package app

import (
	"context"
	"errors"
	"net/http"

	chttp "github.com/ThreeDotsLabs/go-event-driven/v2/common/http"
	"github.com/labstack/echo/v4"
	bookticketsAPI "github.com/therenotomorrow/edd/internal/api/booktickets"
	bookvipbundleAPI "github.com/therenotomorrow/edd/internal/api/bookvipbundle"
	healthAPI "github.com/therenotomorrow/edd/internal/api/health"
	metricsAPI "github.com/therenotomorrow/edd/internal/api/metrics"
	bookingsAPI "github.com/therenotomorrow/edd/internal/api/ops/bookings"
	bookingsidAPI "github.com/therenotomorrow/edd/internal/api/ops/bookingsid"
	showsAPI "github.com/therenotomorrow/edd/internal/api/shows"
	ticketrefundAPI "github.com/therenotomorrow/edd/internal/api/ticketrefund"
	ticketsAPI "github.com/therenotomorrow/edd/internal/api/tickets"
	ticketsstatusAPI "github.com/therenotomorrow/edd/internal/api/ticketsstatus"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql/postgres"
	"github.com/therenotomorrow/edd/internal/settings"
	"github.com/therenotomorrow/edd/pkg/trace"
	"github.com/therenotomorrow/ex"
	"go.opentelemetry.io/contrib/instrumentation/github.com/labstack/echo/otelecho"
)

type Server struct {
	deps   *Dependencies
	router *echo.Echo
	tracer *trace.TracerProvider
	config *settings.Server
}

func NewServer(config *settings.Server, deps *Dependencies, pubsub *PubSub) (*Server, error) {
	uuid.SetGenerator(deps.Generator)
	email.SetValidator(deps.Validator)

	serializable := postgres.Serializable(deps.Database)

	tracer, err := trace.New(trace.Config{
		Service: config.Name,
		Address: config.Address,
	}, trace.WithEndpoint(config.Jaeger.Endpoint))
	if err != nil {
		return nil, ex.Unexpected(err)
	}

	router := chttp.NewEcho()
	router.HidePort = true
	router.Use(otelecho.Middleware("server"))

	router.GET("/health", healthAPI.Get())
	router.GET("/tickets", ticketsAPI.Get(deps.Database))
	router.GET("/ops/bookings", bookingsAPI.Get(deps.Database))
	router.GET("/ops/bookings/:booking_id", bookingsidAPI.Get(deps.Database))

	router.PUT("/ticket-refund/:ticket_id", ticketrefundAPI.Put(pubsub.commandBus))

	router.POST("/tickets-status", ticketsstatusAPI.Post(pubsub.eventBus))
	router.POST("/book-tickets", bookticketsAPI.Post(deps.Database, serializable, pubsub.outbox))
	router.POST("/book-vip-bundle", bookvipbundleAPI.Post(deps.Database, serializable, pubsub.outbox))
	router.POST("/shows", showsAPI.Post(deps.Database))

	router.GET("/metrics", metricsAPI.Get())

	return &Server{
		deps:   deps,
		config: config,
		router: router,
		tracer: tracer,
	}, nil
}

func MustServer(config *settings.Server, deps *Dependencies, pubsub *PubSub) *Server {
	server, err := NewServer(config, deps, pubsub)
	if err != nil {
		panic(err)
	}

	return server
}

func (s *Server) Run(_ context.Context) error {
	err := s.router.Start(s.config.Address)

	switch {
	case errors.Is(err, http.ErrServerClosed):
	case err != nil:
		return ex.Unexpected(err)
	}

	return nil
}

func (s *Server) Stop(ctx context.Context) {
	err := errors.Join(
		s.router.Shutdown(ctx),
		s.tracer.Shutdown(ctx),
	)
	ex.Skip(err)
}
