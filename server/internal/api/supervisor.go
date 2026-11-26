package api

import (
	"net/http"
	"strconv"

	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (a *api) supervisorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/supervisor/sessions", a.officeSessions(store.ReviewPermission))
	mux.HandleFunc("GET /api/supervisor/queue", a.protected(store.ReviewPermission, a.supervisorQueue))
	mux.HandleFunc("GET /api/supervisor/totals", a.protected(store.ReviewPermission, a.supervisorTotals))
	mux.HandleFunc("GET /api/supervisor/sessions/{id}", a.protected(store.ReviewPermission, func(r *http.Request, u store.Identity) (int, any, error) {
		row, err := a.store.SupervisorSession(r.Context(), u, r.PathValue("id"))
		return 200, row, err
	}))
	mux.HandleFunc("POST /api/supervisor/approvals", a.protected(store.ReviewPermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var input struct {
			Items []store.ApprovalItem `json:"items"`
		}
		if err := decode(r, &input); err != nil {
			return 0, nil, err
		}
		result, err := a.store.ApproveNormal(r.Context(), u, input.Items)
		return 200, result, err
	}))
	mux.HandleFunc("POST /api/supervisor/sessions/{id}/review", a.protected(store.ReviewPermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var d store.Decision
		if err := decode(r, &d); err != nil {
			return 0, nil, err
		}
		run, err := a.store.Review(r.Context(), u, r.PathValue("id"), d)
		return 200, run, err
	}))
}

func supervisorQuery(r *http.Request) (store.QueueQuery, error) {
	values := r.URL.Query()
	q := store.QueueQuery{Group: values.Get("group"), Page: 1}
	if q.Group == "" {
		q.Group = "exceptions"
	}
	if page := values.Get("page"); page != "" {
		n, err := strconv.Atoi(page)
		if err != nil || n < 1 {
			return q, problem{400, "Invalid page."}
		}
		q.Page = n
	}
	for name, target := range map[string]*bson.ObjectID{"client": &q.Client, "site": &q.Site} {
		if raw := values.Get(name); raw != "" {
			id, err := bson.ObjectIDFromHex(raw)
			if err != nil || id.IsZero() {
				return q, problem{400, "Invalid " + name + " filter."}
			}
			*target = id
		}
	}
	return q, nil
}
func (a *api) supervisorQueue(r *http.Request, u store.Identity) (int, any, error) {
	q, err := supervisorQuery(r)
	if err != nil {
		return 0, nil, err
	}
	page, err := a.store.SupervisorQueue(r.Context(), u, q)
	return 200, page, err
}
func (a *api) supervisorTotals(r *http.Request, u store.Identity) (int, any, error) {
	q, err := supervisorQuery(r)
	if err != nil {
		return 0, nil, err
	}
	totals, err := a.store.SupervisorTotals(r.Context(), u, q)
	return 200, totals, err
}
