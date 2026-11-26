package maintenance

import (
	"net/http"

	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, storage *store.Store, access *auth.Sessions) {
	c := &controller{store: storage}
	mux.HandleFunc("GET /api/maintenance/meters", access.Require(store.ServicePermission, c.meters))
	mux.HandleFunc("POST /api/maintenance/services", access.Require(store.ServicePermission, c.recordService))
}
