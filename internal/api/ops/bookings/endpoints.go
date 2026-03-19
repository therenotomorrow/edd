package bookingsAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/api/ops/bookings/adapters"
	"github.com/therenotomorrow/edd/internal/api/ops/bookings/usecases"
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
		log := services.APILogFromContext(ctx, "ops.bookings.Get", "ListReadBookings")

		params, err := UnmarshalParams(etx)
		if err != nil {
			log.Error("params failure", "error", err)

			return api.ErrorParams(err)
		}

		bookings, err := cases.ListReadBookings(ctx, usecases.Filters{
			ReceiptIssueAt: params.ReceiptIssueDate,
		})
		if err != nil {
			log.Error("usecase failure", "error", err)

			return Error(err)
		}

		return etx.JSON(http.StatusOK, MarshalResponse(bookings))
	}
}
