package maintenance_test

import (
	"testing"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/store"
)

func TestRoutePermissions(t *testing.T) {
	testutil.CheckProtectedRoutes(t, store.ServicePermission, []testutil.RouteCase{
		{Method: "GET", Path: "/api/maintenance/meters", Status: 200},
		{Method: "GET", Path: "/api/maintenance/machines/000000000000000000000000/services", Status: 404},
		{Method: "GET", Path: "/api/maintenance/services", Status: 200},
		{Method: "POST", Path: "/api/maintenance/services", Status: 400},
	})
}
