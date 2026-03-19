package ticketrefundAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/api/ticketrefund/adapters"
	"github.com/therenotomorrow/edd/internal/api/ticketrefund/usecases"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/pkg/idempotent"
)

func Put(bus pubsub.CommandBus) echo.HandlerFunc {
	var (
		commander = adapters.NewCommander(bus)
		cases     = usecases.New(commander)
	)

	return func(etx echo.Context) error {
		ctx := etx.Request().Context()
		log := services.APILogFromContext(ctx, "ticketrefund.Put", "RefundTicket")

		params, err := UnmarshalParams(etx)
		if err != nil {
			log.Error("params failure", "error", err)

			return api.ErrorParams(err)
		}

		ctx = idempotent.NewContext(etx.Request().Context())

		err = cases.RefundTicket(ctx, params.TicketID)
		if err != nil {
			log.Error("usecase failure", "error", err)

			return Error(err)
		}

		return etx.NoContent(http.StatusAccepted)
	}
}
