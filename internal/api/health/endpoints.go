package healthAPI

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func Get() echo.HandlerFunc {
	return func(etx echo.Context) error {
		return etx.String(http.StatusOK, "ok")
	}
}
