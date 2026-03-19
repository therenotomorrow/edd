package ticketsstatusAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/api"
	"github.com/therenotomorrow/edd/internal/api/ticketsstatus/adapters"
	"github.com/therenotomorrow/edd/internal/api/ticketsstatus/usecases"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/pkg/idempotent"
)

func Post(bus pubsub.EventBus) echo.HandlerFunc {
	var (
		eventer = adapters.NewEventer(bus)
		cases   = usecases.New(eventer)
	)

	return func(etx echo.Context) error {
		ctx := etx.Request().Context()
		log := services.APILogFromContext(ctx, "ticketsstatus.Post", "ProcessTickets")

		tickets, err := UnmarshalPayload(etx)
		if err != nil {
			log.Error("payload failure", "error", err)

			return api.ErrorPayload(err)
		}

		ctx, err = idempotent.FromRequest(etx.Request())
		if err != nil {
			log.Error("idempotent failure", "error", err)

			return Error(err)
		}

		err = cases.ProcessTickets(ctx, tickets)
		if err != nil {
			log.Error("usecase failure", "error", err)

			return Error(err)
		}

		return etx.NoContent(http.StatusOK)
	}
}
