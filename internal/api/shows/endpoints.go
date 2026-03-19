package showsAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/api/shows/adapters"
	"github.com/therenotomorrow/edd/internal/api/shows/usecases"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/services"
)

func Post(db sql.Database) echo.HandlerFunc {
	var (
		storage = adapters.NewStorage(db)
		cases   = usecases.New(storage)
	)

	return func(etx echo.Context) error {
		ctx := etx.Request().Context()
		log := services.APILogFromContext(ctx, "shows.Post", "CreateShow")

		show, err := UnmarshalPayload(etx)
		if err != nil {
			log.Error("payload failure", "error", err)

			return api.ErrorPayload(err)
		}

		show, err = cases.CreateShow(ctx, show)
		if err != nil {
			log.Error("usecase failure", "error", err)

			return Error(err)
		}

		return etx.JSON(http.StatusCreated, MarshalResponse(show))
	}
}
