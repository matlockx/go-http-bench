package router

import (
	"encoding/json"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/matlockx/go-http-bench/payload"
)

// AIDEV-NOTE: HttpRouter uses a compressed radix tree (trie) for routing,
// making it one of the fastest Go routers for pure path matching. Last release
// was 2019 but it remains widely used (27K+ importers) and serves as the
// routing engine inside Gin.

func init() {
	Register(Framework{
		Name:     "httprouter",
		Category: CategoryRouter,
		Handler:  newHTTPRouterHandler,
	})
}

func newHTTPRouterHandler() http.Handler {
	r := httprouter.New()

	r.GET("/small/:id", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.SmallPayload())
	})

	r.GET("/medium/:id", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload.MediumPayload())
	})

	r.POST("/small", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		defer r.Body.Close()
		var u payload.UserSmall
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	r.POST("/medium", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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
