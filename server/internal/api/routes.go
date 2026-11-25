package api

import (
	"net/http"

	"collectionmanager/internal/store"
)

type api struct{ store *store.Store }

func New(storage *store.Store) http.Handler {
	a := &api{store: storage}
	mux := http.NewServeMux()
	a.authRoutes(mux)
	a.operatorRoutes(mux)
	a.supervisorRoutes(mux)
	a.billingRoutes(mux)
	a.maintenanceRoutes(mux)
	a.catalogRoutes(mux)
	return http.NewCrossOriginProtection().Handler(mux)
}
