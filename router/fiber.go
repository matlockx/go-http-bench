package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/matlockx/go-http-bench/payload"
	"github.com/valyala/fasthttp"
)

// AIDEV-NOTE: Fiber uses fasthttp, NOT net/http. It cannot serve as an
// http.Handler. We benchmark via fasthttp.RequestCtx + app.Handler() directly,
// which is how Fiber's own benchmarks work (see fiber/app_test.go
// Benchmark_Communication_Flow). This exercises the full handler pipeline
// (routing + middleware + serialization) without the massive overhead of
// app.Test(), which serializes the request to raw HTTP bytes, pipes through
// a goroutine, and parses back — adding ~3-5× overhead that has nothing to
// do with Fiber's actual performance.

func init() {
	app := newFiberApp()
	handler := app.Handler()

	Register(Framework{
		Name:     "fiber",
		Category: CategoryFramework,
		Handler:  nil, // Fiber doesn't use net/http
		NativeGET: func(path string) (int, []byte, error) {
			ctx := &fasthttp.RequestCtx{}
			ctx.Request.Header.SetMethod(fasthttp.MethodGet)
			ctx.Request.SetRequestURI(path)
			handler(ctx)
			return ctx.Response.StatusCode(), ctx.Response.Body(), nil
		},
		NativePOST: func(path string, contentType string, body []byte) (int, []byte, error) {
			ctx := &fasthttp.RequestCtx{}
			ctx.Request.Header.SetMethod(fasthttp.MethodPost)
			ctx.Request.SetRequestURI(path)
			ctx.Request.Header.SetContentType(contentType)
			ctx.Request.SetBody(body)
			handler(ctx)
			return ctx.Response.StatusCode(), ctx.Response.Body(), nil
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
