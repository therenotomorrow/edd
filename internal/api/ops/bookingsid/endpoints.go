package bookingsidAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/api/ops/bookingsid/adapters"
	"github.com/therenotomorrow/edd/internal/api/ops/bookingsid/usecases"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/services"
)

func Get(db sql.Database) echo.HandlerFunc {
	var (
		storage = adapters.NewStorage(db)
		cases   = usecases.New(storage)
	)

	return func(etx echo.Context) error {
		ctx := etx.Request().Context()
		log := services.APILogFromContext(ctx, "ops.bookingsid.Get", "GetReadBooking")

		params, err := UnmarshalParams(etx)
		if err != nil {
			log.Error("params failure", "error", err)

			return api.ErrorParams(err)
		}

		booking, err := cases.GetReadBooking(ctx, params.BookingID)
		if err != nil {
			log.Error("usecase failure", "error", err)

			return Error(err)
		}

		return etx.JSON(http.StatusOK, MarshalResponse(booking))
	}
}
