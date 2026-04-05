package router

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/matlockx/go-http-bench/payload"
)

func init() {
	Register(Framework{
		Name:     "echo",
		Category: CategoryFramework,
		Handler:  newEchoHandler,
	})
}

func newEchoHandler() http.Handler {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	e.GET("/small/:id", func(c echo.Context) error {
		return c.JSON(http.StatusOK, payload.SmallPayload())
	})

	e.GET("/medium/:id", func(c echo.Context) error {
		return c.JSON(http.StatusOK, payload.MediumPayload())
	})

	e.POST("/small", func(c echo.Context) error {
		var u payload.UserSmall
		if err := c.Bind(&u); err != nil {
			return err
		}
		return c.JSON(http.StatusOK, u)
	})

	e.POST("/medium", func(c echo.Context) error {
		var u payload.UserMedium
		if err := c.Bind(&u); err != nil {
			return err
		}
		return c.JSON(http.StatusOK, u)
	})

	// AIDEV-NOTE: Echo implements http.Handler via its ServeHTTP method,
	// so we can use it directly with httptest.
	return e
}
