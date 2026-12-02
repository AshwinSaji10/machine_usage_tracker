package maintenance

import (
	"net/http"

	"collectionmanager/internal/evidence"
	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, storage *store.Store, access *auth.Sessions, blobs *evidence.Store) {
	c := &controller{store: storage, evidence: blobs}
	mux.HandleFunc("GET /api/maintenance/meters", access.Require(store.ServicePermission, c.meters))
	mux.HandleFunc("GET /api/maintenance/machines/{id}/services", access.Require(store.ServicePermission, c.serviceHistory))
	mux.HandleFunc("GET /api/maintenance/services", access.Require(store.ServicePermission, c.myServiceHistory))
	mux.HandleFunc("POST /api/maintenance/services", access.Require(store.ServicePermission, c.recordService))
}
