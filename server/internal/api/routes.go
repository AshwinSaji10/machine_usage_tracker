package api

import (
	"net/http"

	"collectionmanager/internal/evidence"
	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/modules/billing"
	"collectionmanager/internal/modules/catalog"
	"collectionmanager/internal/modules/maintenance"
	"collectionmanager/internal/modules/operator"
	"collectionmanager/internal/modules/supervisor"
	"collectionmanager/internal/store"
)

func New(storage *store.Store, blobs *evidence.Store) http.Handler {
	mux := http.NewServeMux()
	access := auth.NewSessions(storage)
	access.RegisterRoutes(mux)
	operator.RegisterRoutes(mux, storage, access)
	supervisor.RegisterRoutes(mux, storage, access)
	billing.RegisterRoutes(mux, storage, access)
	maintenance.RegisterRoutes(mux, storage, access, blobs)
	catalog.RegisterRoutes(mux, storage, access)
	return http.NewCrossOriginProtection().Handler(mux)
}
