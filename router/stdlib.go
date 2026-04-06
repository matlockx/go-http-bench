package router

import (
	"encoding/json"
	"net/http"

	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: Uses Go 1.22+ enhanced ServeMux routing with method matching
// and path wildcards. This is the baseline — all other routers/frameworks
// are compared against stdlib performance.
//
// json.Encoder.Encode errors are intentionally discarded because the
// response writer is an httptest.ResponseRecorder that never fails on Write.
// Encoder.Encode also appends a trailing '\n' that framework JSON helpers
// (echo, gin, fiber, hertz) do not — the 1-byte difference is negligible.

func init() {
	Register(Framework{
		Name:     "stdlib",
		Category: CategoryRouter,
		Handler:  newStdlibHandler,
	})
}

func newStdlibHandler() http.Handler {
	mux := http.NewServeMux()

	// GET /small/{id} — return small JSON payload
	mux.HandleFunc("GET /small/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.SmallPayload())
	})

	// GET /medium/{id} — return medium JSON payload
	mux.HandleFunc("GET /medium/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.MediumPayload())
	})

	// POST /small — decode small JSON, re-encode as response
	mux.HandleFunc("POST /small", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var u payload.UserSmall
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	// POST /medium — decode medium JSON, re-encode as response
	mux.HandleFunc("POST /medium", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var u payload.UserMedium
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	return mux
}
