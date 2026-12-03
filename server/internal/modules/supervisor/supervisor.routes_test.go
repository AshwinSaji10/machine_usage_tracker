package supervisor_test

import (
	"testing"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/store"
)

func TestRoutePermissions(t *testing.T) {
	testutil.CheckProtectedRoutes(t, store.ReviewPermission, []testutil.RouteCase{
		{Method: "GET", Path: "/api/supervisor/sessions", Status: 200},
		{Method: "GET", Path: "/api/supervisor/queue", Status: 200},
		{Method: "GET", Path: "/api/supervisor/scope", Status: 200},
		{Method: "GET", Path: "/api/supervisor/totals", Status: 200},
		{Method: "GET", Path: "/api/supervisor/sessions/test-session", Status: 404},
		{Method: "POST", Path: "/api/supervisor/approvals", Status: 400},
		{Method: "POST", Path: "/api/supervisor/sessions/test-session/review", Status: 400},
	})
}
