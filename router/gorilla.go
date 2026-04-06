package router

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: Gorilla Mux is effectively in maintenance mode (last release
// Oct 2023). It uses a less efficient routing algorithm than radix-tree routers
// (Chi, HttpRouter) but remains one of the most widely imported Go routers.

func init() {
	Register(Framework{
		Name:     "gorilla",
		Category: CategoryRouter,
		Handler:  newGorillaHandler,
	})
}

func newGorillaHandler() http.Handler {
	r := mux.NewRouter()

	r.HandleFunc("/small/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.SmallPayload())
	}).Methods("GET")

	r.HandleFunc("/medium/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.MediumPayload())
	}).Methods("GET")

	r.HandleFunc("/small", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var u payload.UserSmall
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	}).Methods("POST")

	r.HandleFunc("/medium", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var u payload.UserMedium
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	}).Methods("POST")

	return r
}
