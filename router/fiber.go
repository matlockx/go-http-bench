package router

import (
	"bytes"
	"io"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: Fiber uses fasthttp, NOT net/http. It cannot serve as an
// http.Handler. We use fiber's built-in app.Test() for benchmarking,
// which exercises the full request lifecycle without network overhead.
// This is the fairest way to benchmark Fiber against net/http-based routers.
//
// Fiber v2's Test() signature: Test(req *http.Request, msTimeout ...int)
// Passing -1 disables the timeout.
//
// The POST request must set Content-Length because Fiber's app.Test() converts
// the *http.Request to a raw HTTP/1.1 byte stream that fasthttp then parses.
// Without Content-Length, fasthttp cannot determine the body boundary and
// returns "error when reading request headers: EOF".

func init() {
	app := newFiberApp()

	Register(Framework{
		Name:     "fiber",
		Category: CategoryFramework,
		Handler:  nil, // Fiber doesn't use net/http
		NativeGET: func(path string) (int, []byte, error) {
			req, err := http.NewRequest(http.MethodGet, path, nil)
			if err != nil {
				return 0, nil, err
			}
			resp, err := app.Test(req, -1)
			if err != nil {
				return 0, nil, err
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			return resp.StatusCode, body, err
		},
		NativePOST: func(path string, contentType string, body []byte) (int, []byte, error) {
			req, err := http.NewRequest(http.MethodPost, path, bytes.NewReader(body))
			if err != nil {
				return 0, nil, err
			}
			req.Header.Set("Content-Type", contentType)
			req.ContentLength = int64(len(body))
			resp, err := app.Test(req, -1)
			if err != nil {
				return 0, nil, err
			}
			defer resp.Body.Close()
			respBody, err := io.ReadAll(resp.Body)
			return resp.StatusCode, respBody, err
		},
	})
}

func newFiberApp() *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	app.Get("/small/:id", func(c *fiber.Ctx) error {
		return c.JSON(payload.SmallPayload())
	})

	app.Get("/medium/:id", func(c *fiber.Ctx) error {
		return c.JSON(payload.MediumPayload())
	})

	app.Post("/small", func(c *fiber.Ctx) error {
		var u payload.UserSmall
		if err := c.BodyParser(&u); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(u)
	})

	app.Post("/medium", func(c *fiber.Ctx) error {
		var u payload.UserMedium
		if err := c.BodyParser(&u); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(u)
	})

	return app
}
