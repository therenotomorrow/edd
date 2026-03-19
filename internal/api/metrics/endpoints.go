package metricsAPI

import (
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Get() echo.HandlerFunc {
	metrics := promhttp.Handler()

	return func(etx echo.Context) error {
		metrics.ServeHTTP(etx.Response(), etx.Request())

		return nil
	}
}
