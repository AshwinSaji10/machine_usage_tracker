package billing

import (
	"net/http"

	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, storage *store.Store, access *auth.Sessions) {
	c := &controller{store: storage}
	mux.HandleFunc("GET /api/billing/sessions", access.Require(store.BillingPermission, c.listSessions))
	mux.HandleFunc("POST /api/billing/statements", access.Require(store.BillingPermission, c.issueStatement))
}
