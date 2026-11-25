package api

import (
	"net/http"

	"collectionmanager/internal/store"
)

func (a *api) billingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/billing/sessions", a.officeSessions(store.BillingPermission))
	mux.HandleFunc("POST /api/billing/statements", a.protected(store.BillingPermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var input store.StatementRequest
		if err := decode(r, &input); err != nil {
			return 0, nil, err
		}
		st, err := a.store.Issue(r.Context(), u, input)
		return 200, st, err
	}))
}
