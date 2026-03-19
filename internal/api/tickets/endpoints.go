package ticketsAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api/tickets/adapters"
	"github.com/therenotomorrow/edd/internal/api/tickets/usecases"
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
		log := services.APILogFromContext(ctx, "tickets.Get", "ListTickets")

		tickets, err := cases.ListTickets(ctx)
		if err != nil {
			log.Error("usecase failure", "error", err)

			return Error(err)
		}

		return etx.JSON(http.StatusOK, MarshalResponse(tickets))
	}
}
