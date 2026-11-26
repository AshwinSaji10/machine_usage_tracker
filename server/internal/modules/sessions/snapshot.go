package sessions

import (
	"context"
	"time"

	"collectionmanager/internal/store"
)

// Snapshot returns the live, scoped office view shared by billing and supervisor routes.
func Snapshot(ctx context.Context, storage *store.Store, user store.Identity, permission string) (int, any, error) {
	now := time.Now().UTC()
	rows, err := storage.Sessions(ctx, user, permission)
	return 200, map[string]any{"asOf": now, "sessions": rows}, err
}
