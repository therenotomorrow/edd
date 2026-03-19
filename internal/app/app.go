package app

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/therenotomorrow/edd/internal/clients"
	"github.com/therenotomorrow/edd/internal/clients/deadnation"
	"github.com/therenotomorrow/edd/internal/clients/files"
	"github.com/therenotomorrow/edd/internal/clients/payments"
	"github.com/therenotomorrow/edd/internal/clients/receipts"
	"github.com/therenotomorrow/edd/internal/clients/spreadsheet"
	"github.com/therenotomorrow/edd/internal/clients/transport"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	broker "github.com/therenotomorrow/edd/internal/infrastructure/broker/redis"
	"github.com/therenotomorrow/edd/internal/infrastructure/metrics"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub/redis"
	psSchema "github.com/therenotomorrow/edd/internal/infrastructure/pubsub/schema"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql/postgres"
	dbSchema "github.com/therenotomorrow/edd/internal/infrastructure/sql/schema"
	"github.com/therenotomorrow/edd/internal/services/commander"
	"github.com/therenotomorrow/edd/internal/services/datalake"
	"github.com/therenotomorrow/edd/internal/services/eventer"
	"github.com/therenotomorrow/edd/internal/services/manager"
	"github.com/therenotomorrow/edd/internal/services/migrator"
	"github.com/therenotomorrow/edd/internal/services/readmodels"
	"github.com/therenotomorrow/edd/internal/settings"
	"github.com/therenotomorrow/edd/pkg/generate"
	redislib "github.com/therenotomorrow/edd/pkg/redis"
	"github.com/therenotomorrow/edd/pkg/slog"
	sqlxlib "github.com/therenotomorrow/edd/pkg/sqlx"
	"github.com/therenotomorrow/edd/pkg/validate"
	"github.com/therenotomorrow/ex"
)

type App struct {
	deps     *Dependencies
	logger   *slog.Logger
	server   *Server
	pubsub   *PubSub
	migrator *migrator.Migrator
}

func New(config *settings.Settings, deps *Dependencies, logger *slog.Logger) (*App, error) {
	uuid.SetGenerator(deps.Generator)
	email.SetValidator(deps.Validator)

	var (
		errs         error
		wlogger      = watermill.NewSlogLogger(logger)
		serializable = postgres.Serializable(deps.Database)
		repeatable   = postgres.RepeatableRead(deps.Database)
		rSubscriber  = redis.NewSubscriber(deps.Broker, wlogger)
	)

	var (
		pubsub = MustPubSub(&config.PubSub, deps, logger)
		server = MustServer(&config.Server, deps, pubsub)
	)

	var (
		commands = commander.New(
			deps.Database,
			serializable,
			pubsub.eventBus,
			pubsub.outbox,
			deps.Transport,
			deps.Receipts,
			deps.Payments,
		)
		dataLake = datalake.New(pubsub.config.Events.Topic, deps.Database, rSubscriber)
		events   = eventer.New(
			deps.Database,
			pubsub.eventBus,
			deps.Files,
			deps.Receipts,
			deps.Spreadsheet,
			deps.DeadNation,
		)
		man        = manager.New(deps.Database, serializable, pubsub.eventBus, pubsub.commandBus)
		readModels = readmodels.New(deps.Database, repeatable, pubsub.eventBus)
		mig        = migrator.New(deps.Database, readModels)
	)

	errs = errors.Join(errs, dataLake.Register(pubsub.router))
	errs = errors.Join(errs, commands.Register(pubsub.commandProcessor))
	errs = errors.Join(errs, events.Register(pubsub.eventProcessor))
	errs = errors.Join(errs, man.Register(pubsub.eventProcessor))

	errs = errors.Join(errs, readModels.Register(pubsub.eventProcessor))
	if errs != nil {
		return nil, errs
	}

	return &App{
		deps:     deps,
		logger:   logger,
		server:   server,
		pubsub:   pubsub,
		migrator: mig,
	}, nil
}

func Must(config *settings.Settings, deps *Dependencies, logger *slog.Logger) *App {
	app, err := New(config, deps, logger)
	if err != nil {
		panic(err)
	}

	return app
}

func Default(config *settings.Settings) *App {
	logger := slog.New(slog.WithType("json"), slog.WithDebug())
	apis := clients.Must(
		clients.Config{Address: config.Gateway.Address},
		clients.WithRequestEditor(func(ctx context.Context, req *http.Request) error {
			req.Header.Set(log.CorrelationIDHttpHeader, log.CorrelationIDFromContext(ctx))

			return nil
		}),
	)

	return Must(config, &Dependencies{
		Database:    postgres.Must(sqlxlib.Must(sqlxlib.Config{DSN: config.Postgres.DSN})),
		Broker:      broker.New(redislib.Must(redislib.Config{Address: config.Redis.Address})),
		Generator:   generate.New(),
		Validator:   validate.New(),
		Payments:    payments.New(apis.Payments),
		DeadNation:  deadnation.New(apis.DeadNation),
		Receipts:    receipts.New(apis.Receipts),
		Files:       files.New(apis.Files),
		Spreadsheet: spreadsheet.New(apis.Spreadsheets),
		Transport:   transport.New(apis.Transportation),
	}, logger)
}

func (app *App) Run(ctx context.Context) {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err := errors.Join(
		dbSchema.InitSchema(ctx, app.deps.Database),
		psSchema.InitSchema(ctx, app.deps.Database, app.pubsub.config.Outbox.Topic),
	)
	ex.Panic(err)

	defer app.Stop(ctx)

	go func() {
		app.logger.Info("start migrator")
		err := app.migrator.Run(ctx)
		ex.Panic(err)
		app.logger.Info("stop migrator")
	}()

	go func() {
		app.logger.Info("start metrics")

		err := metrics.Run(ctx)
		ex.Panic(err)
	}()

	go func() {
		app.logger.Info("start pubsub")
		err := app.pubsub.Run(ctx)
		ex.Panic(err)
	}()

	go func() {
		<-app.pubsub.router.Running()

		app.logger.Info("start server")
		err := app.server.Run(ctx)
		ex.Panic(err)
	}()

	<-ctx.Done()
}

func (app *App) Stop(ctx context.Context) {
	defer app.deps.Close()

	app.logger.Info("stop server")
	app.server.Stop(ctx)

	app.logger.Info("stop pubsub")
	app.pubsub.Stop(ctx)
}
