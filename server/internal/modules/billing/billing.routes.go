package billing

import (
	"net/http"

	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, storage *store.Store, access *auth.Sessions) {
	c := &controller{store: storage}
	mux.HandleFunc("GET /api/billing/catalog", access.Require(store.BillingPermission, c.catalog))
	mux.HandleFunc("GET /api/billing/sessions", access.Require(store.BillingPermission, c.listSessions))
	mux.HandleFunc("GET /api/billing/escalations", access.Require(store.BillingPermission, c.listEscalations))
	mux.HandleFunc("GET /api/billing/sessions/{id}", access.Require(store.BillingPermission, c.session))
	mux.HandleFunc("POST /api/billing/sessions/{id}/resolve", access.Require(store.BillingPermission, c.resolve))
	mux.HandleFunc("POST /api/billing/statements", access.Require(store.BillingPermission, c.issueStatement))
}
