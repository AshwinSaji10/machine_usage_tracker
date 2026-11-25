package api

import (
	"net/http"
	"slices"
	"time"

	"collectionmanager/internal/schema"
	"collectionmanager/internal/store"
)

// Operators receive their own log. Negotiated rates and review notes belong to the office views.
func operatorLog(r schema.Session) map[string]any {
	return map[string]any{"id": r.ID, "machineId": r.Machine, "machineName": r.MachineName, "assetCode": r.Asset,
		"siteId": r.Site, "siteName": r.SiteName, "startedAt": r.Start, "stoppedAt": r.Stop, "status": r.Status,
		"startReceived": r.Received, "stopReceived": r.StopReceived, "revision": r.Revision}
}

func (a *api) operatorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/operator/machines", serve(a.machines))
	mux.HandleFunc("GET /api/operator/sessions", a.protected(store.OperatePermission, func(r *http.Request, u store.Identity) (int, any, error) {
		now := time.Now().UTC()
		rows, err := a.store.Sessions(r.Context(), u, store.OperatePermission)
		logs := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			logs = append(logs, operatorLog(row))
		}
		return 200, map[string]any{"asOf": now, "sessions": logs}, err
	}))
	mux.HandleFunc("POST /api/operator/events", a.protected(store.OperatePermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var e store.UsageEvent
		if err := decode(r, &e); err != nil {
			return 0, nil, err
		}
		run, err := a.store.ApplyEvent(r.Context(), u, e)
		return 200, operatorLog(run), err
	}))
}

func (a *api) machines(r *http.Request) (int, any, error) {
	user, err := a.current(r)
	if err != nil {
		return 0, nil, err
	}
	if !slices.Contains(user.Permissions, store.OperatePermission) {
		return 0, nil, problem{403, "No operator workspace assigned."}
	}
	machines, err := a.store.Machines(r.Context(), user)
	return 200, machines, err
}
