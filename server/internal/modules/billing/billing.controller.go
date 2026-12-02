package billing

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/modules/sessions"
	"collectionmanager/internal/store"
)

type controller struct{ store *store.Store }

func (c *controller) catalog(r *http.Request, u store.Identity) (int, any, error) {
	catalog, err := c.store.BillingCatalog(r.Context(), u)
	return 200, catalog, err
}

func (c *controller) listSessions(r *http.Request, u store.Identity) (int, any, error) {
	return sessions.Snapshot(r.Context(), c.store, u, store.BillingPermission)
}

func (c *controller) listEscalations(r *http.Request, u store.Identity) (int, any, error) {
	rows, err := c.store.BillingEscalations(r.Context(), u)
	return 200, rows, err
}

func (c *controller) session(r *http.Request, u store.Identity) (int, any, error) {
	row, err := c.store.BillingSession(r.Context(), u, r.PathValue("id"))
	return 200, row, err
}

func (c *controller) resolve(r *http.Request, u store.Identity) (int, any, error) {
	var d store.Decision
	if err := httpapi.Decode(r, &d); err != nil {
		return 0, nil, err
	}
	run, err := c.store.BillingResolve(r.Context(), u, r.PathValue("id"), d)
	return 200, run, err
}

func (c *controller) issueStatement(r *http.Request, u store.Identity) (int, any, error) {
	var input store.StatementRequest
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	st, err := c.store.Issue(r.Context(), u, input)
	return 200, st, err
}
