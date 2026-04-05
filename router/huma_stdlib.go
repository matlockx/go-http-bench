package router

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// AIDEV-NOTE: Huma on stdlib uses Go 1.22+ http.ServeMux as the underlying
// router. Comparing huma-chi vs huma-stdlib reveals how much the underlying
// router affects Huma's overall performance.

func init() {
	Register(Framework{
		Name:     "huma-stdlib",
		Category: CategoryFramework,
		Handler:  newHumaStdlibHandler,
	})
}

func newHumaStdlibHandler() http.Handler {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Benchmark", "1.0.0")
	config.DocsPath = ""
	config.OpenAPIPath = ""
	api := humago.New(mux, config)
	registerHumaRoutes(api)
	return mux
}
