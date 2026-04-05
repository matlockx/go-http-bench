package router

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: Huma is a meta-framework that wraps other routers and adds
// typed operations with automatic JSON binding and OpenAPI generation.
// This adapter uses Chi as the underlying router, so the benchmark measures
// Huma's typed-operation overhead on top of Chi's routing performance.

func init() {
	Register(Framework{
		Name:     "huma-chi",
		Category: CategoryFramework,
		Handler:  newHumaChiHandler,
	})
}

// Huma input/output types for the small payload.
type (
	humaGetSmallInput struct {
		ID string `path:"id"`
	}
	humaSmallOutput struct {
		Body payload.UserSmall
	}
	humaPostSmallInput struct {
		Body payload.UserSmall
	}
)

// Huma input/output types for the medium payload.
type (
	humaGetMediumInput struct {
		ID string `path:"id"`
	}
	humaMediumOutput struct {
		Body payload.UserMedium
	}
	humaPostMediumInput struct {
		Body payload.UserMedium
	}
)

func registerHumaRoutes(api huma.API) {
	huma.Get(api, "/small/{id}", func(ctx context.Context, input *humaGetSmallInput) (*humaSmallOutput, error) {
		resp := &humaSmallOutput{}
		resp.Body = payload.SmallPayload()
		return resp, nil
	})

	huma.Get(api, "/medium/{id}", func(ctx context.Context, input *humaGetMediumInput) (*humaMediumOutput, error) {
		resp := &humaMediumOutput{}
		resp.Body = payload.MediumPayload()
		return resp, nil
	})

	huma.Post(api, "/small", func(ctx context.Context, input *humaPostSmallInput) (*humaSmallOutput, error) {
		resp := &humaSmallOutput{}
		resp.Body = input.Body
		return resp, nil
	})

	huma.Post(api, "/medium", func(ctx context.Context, input *humaPostMediumInput) (*humaMediumOutput, error) {
		resp := &humaMediumOutput{}
		resp.Body = input.Body
		return resp, nil
	})
}

func newHumaChiHandler() http.Handler {
	r := chi.NewMux()
	config := huma.DefaultConfig("Benchmark", "1.0.0")
	// Disable OpenAPI documentation endpoints for benchmarking
	config.DocsPath = ""
	config.OpenAPIPath = ""
	api := humachi.New(r, config)
	registerHumaRoutes(api)
	return r
}
