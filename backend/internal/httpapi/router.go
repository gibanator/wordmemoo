package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"wordmemoo/backend/internal/db"
)

type API struct {
	store     *db.Store
	devUserID string
}

func NewRouter(store *db.Store, devUserID string) http.Handler {
	api := &API{store: store, devUserID: devUserID}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/health", api.health)

	r.Route("/v1", func(r chi.Router) {
		r.Use(api.devUser)

		r.Get("/entries", api.notImplemented("list entries"))
		r.Post("/entries", api.notImplemented("create entry"))
		r.Patch("/entries/{id}", api.notImplemented("update entry"))
		r.Delete("/entries/{id}", api.notImplemented("delete entry"))
		r.Get("/reviews/due", api.notImplemented("list due reviews"))
		r.Post("/reviews/{entry_id}", api.notImplemented("record review"))
		r.Post("/sync", api.notImplemented("sync changes"))
	})

	return r
}

func (api *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":              "ok",
		"database_configured": api.store != nil,
	})
}

func (api *API) notImplemented(operation string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"error":     "not_implemented",
			"operation": operation,
			"user_id":   userIDFromRequest(r),
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
