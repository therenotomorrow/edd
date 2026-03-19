package bookvipbundleAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/api/bookvipbundle/adapters"
	"github.com/therenotomorrow/edd/internal/api/bookvipbundle/usecases"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/services"
)

func Post(db sql.Database, uow sql.UnitOfWork, box pubsub.Outbox) echo.HandlerFunc {
	var (
		storage = adapters.NewStorage(db)
		outbox  = adapters.NewOutbox(box)
		cases   = usecases.New(storage, outbox, uow)
	)

	return func(etx echo.Context) error {
		ctx := etx.Request().Context()
		log := services.APILogFromContext(ctx, "bookvipbundle.Post", "BookVIPBundle")

		bundle, err := UnmarshalPayload(etx)
		if err != nil {
			log.Error("payload failure", "error", err)

			return api.ErrorPayload(err)
		}

		bundle, err = cases.BookVIPBundle(ctx, bundle)
		if err != nil {
			log.Error("usecase failure", "error", err)

			return Error(err)
		}

		return etx.JSON(http.StatusCreated, MarshalResponse(bundle))
	}
}
