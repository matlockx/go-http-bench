// Package router defines a common interface for HTTP framework benchmarking.
//
// Each framework adapter registers itself via an init() function, providing
// a consistent API surface for the benchmark harness to exercise.
package router

import "net/http"

// AIDEV-NOTE: Two categories of frameworks exist with fundamentally different
// test approaches:
//   - "router" category: uses net/http under the hood, benchmarked via httptest
//   - "framework" category: may use custom networking (Fiber=fasthttp, Hertz=netpoll),
//     benchmarked via their native test utilities for fairness
//
// The Handler field is nil for non-net/http frameworks (Fiber, Hertz).
// Those frameworks provide NativeTest functions instead.

// Category classifies a framework as a simple router or a full framework.
type Category string

const (
	CategoryRouter    Category = "router"
	CategoryFramework Category = "framework"
)

// Framework describes an HTTP framework or router adapter for benchmarking.
type Framework struct {
	// Name is the display name (e.g. "echo", "gin", "net/http").
	Name string

	// Category is either "router" (manual JSON) or "framework" (built-in JSON binding).
	Category Category

	// Handler returns an http.Handler wired with GET and POST routes.
	// Nil for frameworks that don't use net/http (Fiber, Hertz).
	Handler func() http.Handler

	// NativeGET executes a native GET request and returns the response body.
	// Used for frameworks with custom networking (Fiber, Hertz).
	// The path argument includes the full path (e.g. "/small/1").
	NativeGET func(path string) (statusCode int, body []byte, err error)

	// NativePOST executes a native POST request and returns the response body.
	// Used for frameworks with custom networking (Fiber, Hertz).
	NativePOST func(path string, contentType string, body []byte) (statusCode int, respBody []byte, err error)
}

// IsNative returns true if this framework should be benchmarked via native APIs
// rather than net/http's httptest.
func (f *Framework) IsNative() bool {
	return f.Handler == nil && f.NativeGET != nil
}

// registry holds all registered framework adapters.
var registry []Framework

// Register adds a framework adapter to the global registry.
// Called from init() functions in each adapter file.
func Register(f Framework) {
	registry = append(registry, f)
}

// All returns all registered framework adapters.
func All() []Framework {
	return registry
}

// ByCategory returns frameworks filtered by category.
func ByCategory(c Category) []Framework {
	var result []Framework
	for _, f := range registry {
		if f.Category == c {
			result = append(result, f)
		}
	}
	return result
}
