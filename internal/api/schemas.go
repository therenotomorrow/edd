package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/therenotomorrow/edd/internal/domain/cash"
	"github.com/therenotomorrow/ex"
)

type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

func ToMoney(money cash.Money) Money {
	return Money{
		Amount:   money.Amount,
		Currency: money.Currency.String(),
	}
}

const (
	errInvalidPayload ex.Error = "invalid payload"
	errInvalidParams  ex.Error = "invalid params"
)

func ErrorPayload(err error) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusUnprocessableEntity, errInvalidPayload.Because(err))
}

func ErrorParams(err error) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusUnprocessableEntity, errInvalidParams.Because(err))
}
