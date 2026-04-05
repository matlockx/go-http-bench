package router

import (
	"bytes"
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/config"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: Hertz uses ByteDance's Netpoll, NOT net/http. Like Fiber, we
// benchmark via its native test utilities (ut.PerformRequest) for fairness.
// The route.Engine is created directly to avoid starting a network listener.

func init() {
	engine := newHertzEngine()

	Register(Framework{
		Name:     "hertz",
		Category: CategoryFramework,
		Handler:  nil, // Hertz doesn't use net/http
		NativeGET: func(path string) (int, []byte, error) {
			w := ut.PerformRequest(engine, "GET", path, nil)
			return w.Code, w.Body.Bytes(), nil
		},
		NativePOST: func(path string, contentType string, body []byte) (int, []byte, error) {
			w := ut.PerformRequest(engine, "POST", path,
				&ut.Body{Body: bytes.NewReader(body), Len: len(body)},
				ut.Header{Key: "Content-Type", Value: contentType},
			)
			return w.Code, w.Body.Bytes(), nil
		},
	})
}

func newHertzEngine() *route.Engine {
	// AIDEV-NOTE: Suppress Hertz's debug logs (route registration messages)
	// that would otherwise pollute benchmark/test output. SetSilentMode only
	// mutes engine error logs; we also raise the log level to Warn to suppress
	// the Debug-level route registration messages from SystemLogger().Debugf().
	hlog.SetSilentMode(true)
	hlog.SetLevel(hlog.LevelWarn)

	opts := config.NewOptions([]config.Option{})
	engine := route.NewEngine(opts)

	engine.GET("/small/:id", func(ctx context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, payload.SmallPayload())
	})

	engine.GET("/medium/:id", func(ctx context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, payload.MediumPayload())
	})

	engine.POST("/small", func(ctx context.Context, c *app.RequestContext) {
		var u payload.UserSmall
		if err := c.BindJSON(&u); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		c.JSON(consts.StatusOK, u)
	})

	engine.POST("/medium", func(ctx context.Context, c *app.RequestContext) {
		var u payload.UserMedium
		if err := c.BindJSON(&u); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		c.JSON(consts.StatusOK, u)
	})

	return engine
}
