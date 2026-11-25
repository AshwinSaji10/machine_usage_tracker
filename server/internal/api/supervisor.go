package api

import (
	"net/http"

	"collectionmanager/internal/store"
)

func (a *api) supervisorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/supervisor/sessions", a.officeSessions(store.ReviewPermission))
	mux.HandleFunc("POST /api/supervisor/sessions/{id}/review", a.protected(store.ReviewPermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var d store.Decision
		if err := decode(r, &d); err != nil {
			return 0, nil, err
		}
		run, err := a.store.Review(r.Context(), u, r.PathValue("id"), d)
		return 200, run, err
	}))
}
