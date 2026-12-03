package supervisor

import (
	"net/http"

	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, storage *store.Store, access *auth.Sessions) {
	c := &controller{store: storage}
	mux.HandleFunc("GET /api/supervisor/sessions", access.Require(store.ReviewPermission, c.listSessions))
	mux.HandleFunc("GET /api/supervisor/queue", access.Require(store.ReviewPermission, c.queue))
	mux.HandleFunc("GET /api/supervisor/scope", access.Require(store.ReviewPermission, c.scope))
	mux.HandleFunc("GET /api/supervisor/totals", access.Require(store.ReviewPermission, c.totals))
	mux.HandleFunc("GET /api/supervisor/sessions/{id}", access.Require(store.ReviewPermission, c.session))
	mux.HandleFunc("POST /api/supervisor/approvals", access.Require(store.ReviewPermission, c.approveNormal))
	mux.HandleFunc("POST /api/supervisor/sessions/{id}/review", access.Require(store.ReviewPermission, c.review))
}
