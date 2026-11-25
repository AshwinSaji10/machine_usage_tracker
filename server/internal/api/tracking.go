package api

import (
	"net/http"
	"time"

	"collectionmanager/internal/store"
)

// officeSessions shares the snapshot response for the review and billing dashboards.
func (a *api) officeSessions(permission string) http.HandlerFunc {
	return a.protected(permission, func(r *http.Request, u store.Identity) (int, any, error) {
		now := time.Now().UTC()
		rows, err := a.store.Sessions(r.Context(), u, permission)
		return 200, map[string]any{"asOf": now, "sessions": rows}, err
	})
}
