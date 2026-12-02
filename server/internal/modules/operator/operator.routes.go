package operator

import (
	"net/http"

	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, storage *store.Store, access *auth.Sessions) {
	c := &controller{store: storage}
	mux.HandleFunc("GET /api/operator/machines", access.SignedIn(c.machines))
	mux.HandleFunc("GET /api/operator/machines/by-code", access.SignedIn(c.machineByCode))
	mux.HandleFunc("GET /api/operator/sessions", access.Require(store.OperatePermission, c.sessions))
	mux.HandleFunc("POST /api/operator/events", access.Require(store.OperatePermission, c.recordEvent))
}
