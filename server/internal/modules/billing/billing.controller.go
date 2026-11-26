package billing

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/modules/sessions"
	"collectionmanager/internal/store"
)

type controller struct{ store *store.Store }

func (c *controller) listSessions(r *http.Request, u store.Identity) (int, any, error) {
	return sessions.Snapshot(r.Context(), c.store, u, store.BillingPermission)
}

func (c *controller) issueStatement(r *http.Request, u store.Identity) (int, any, error) {
	var input store.StatementRequest
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	st, err := c.store.Issue(r.Context(), u, input)
	return 200, st, err
}
