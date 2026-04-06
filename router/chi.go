package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: Chi is the closest to stdlib in API surface — it uses the
// standard http.Handler/http.HandlerFunc signatures. The main difference is
// Chi's radix-tree based router and its middleware composition model.

func init() {
	Register(Framework{
		Name:     "chi",
		Category: CategoryRouter,
		Handler:  newChiHandler,
	})
}

func newChiHandler() http.Handler {
	r := chi.NewRouter()

	r.Get("/small/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.SmallPayload())
	})

	r.Get("/medium/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.MediumPayload())
	})

	r.Post("/small", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var u payload.UserSmall
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	r.Post("/medium", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var u payload.UserMedium
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	return r
}
