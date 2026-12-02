package operator

import (
	"net/http"
	"slices"
	"time"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/schema"
	"collectionmanager/internal/store"
)

type controller struct{ store *store.Store }

// Operators receive their own log. Negotiated rates and review notes belong to the office views.
func operatorLog(r schema.Session) map[string]any {
	return map[string]any{"id": r.ID, "machineId": r.Machine, "machineName": r.MachineName, "assetCode": r.Asset,
		"siteId": r.Site, "siteName": r.SiteName, "startedAt": r.Start, "stoppedAt": r.Stop, "status": r.Status,
		"startReceived": r.Received, "stopReceived": r.StopReceived, "revision": r.Revision}
}

func (c *controller) sessions(r *http.Request, u store.Identity) (int, any, error) {
	now := time.Now().UTC()
	rows, err := c.store.Sessions(r.Context(), u, store.OperatePermission)
	logs := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		logs = append(logs, operatorLog(row))
	}
	return 200, map[string]any{"asOf": now, "sessions": logs}, err
}

func (c *controller) recordEvent(r *http.Request, u store.Identity) (int, any, error) {
	var e store.UsageEvent
	if err := httpapi.Decode(r, &e); err != nil {
		return 0, nil, err
	}
	run, err := c.store.ApplyEvent(r.Context(), u, e)
	return 200, operatorLog(run), err
}

func (c *controller) machines(r *http.Request, user store.Identity) (int, any, error) {
	if !slices.Contains(user.Permissions, store.OperatePermission) {
		return 0, nil, httpapi.Error(403, "No operator workspace assigned.")
	}
	machines, err := c.store.Machines(r.Context(), user)
	return 200, machines, err
}

func (c *controller) machineByCode(r *http.Request, user store.Identity) (int, any, error) {
	if !slices.Contains(user.Permissions, store.OperatePermission) {
		return 0, nil, httpapi.Error(403, "No operator workspace assigned.")
	}
	machine, err := c.store.MachineByCode(r.Context(), user, r.URL.Query().Get("code"))
	return 200, machine, err
}
