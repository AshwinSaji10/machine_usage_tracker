package supervisor

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/modules/sessions"
	"collectionmanager/internal/store"
)

type controller struct{ store *store.Store }

func (c *controller) listSessions(r *http.Request, u store.Identity) (int, any, error) {
	return sessions.Snapshot(r.Context(), c.store, u, store.ReviewPermission)
}

func (c *controller) session(r *http.Request, u store.Identity) (int, any, error) {
	row, err := c.store.SupervisorSession(r.Context(), u, r.PathValue("id"))
	return 200, row, err
}

func (c *controller) approveNormal(r *http.Request, u store.Identity) (int, any, error) {
	var input struct {
		Items []store.ApprovalItem `json:"items"`
	}
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	result, err := c.store.ApproveNormal(r.Context(), u, input.Items)
	return 200, result, err
}

func (c *controller) review(r *http.Request, u store.Identity) (int, any, error) {
	var d store.Decision
	if err := httpapi.Decode(r, &d); err != nil {
		return 0, nil, err
	}
	run, err := c.store.Review(r.Context(), u, r.PathValue("id"), d)
	return 200, run, err
}

func (c *controller) queue(r *http.Request, u store.Identity) (int, any, error) {
	q, err := supervisorQueueQuery(r)
	if err != nil {
		return 0, nil, err
	}
	page, err := c.store.SupervisorQueue(r.Context(), u, q)
	return 200, page, err
}

func (c *controller) scope(r *http.Request, u store.Identity) (int, any, error) {
	scope, err := c.store.SupervisorScope(r.Context(), u)
	return 200, scope, err
}

func (c *controller) totals(r *http.Request, u store.Identity) (int, any, error) {
	q, err := supervisorQuery(r)
	if err != nil {
		return 0, nil, err
	}
	totals, err := c.store.SupervisorTotals(r.Context(), u, q)
	return 200, totals, err
}
