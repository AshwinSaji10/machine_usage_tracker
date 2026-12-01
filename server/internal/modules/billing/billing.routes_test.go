package billing_test

import (
	"testing"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/store"
)

func TestRoutePermissions(t *testing.T) {
	testutil.CheckProtectedRoutes(t, store.BillingPermission, []testutil.RouteCase{
		{Method: "GET", Path: "/api/billing/catalog", Status: 200},
		{Method: "GET", Path: "/api/billing/sessions", Status: 200},
		{Method: "GET", Path: "/api/billing/escalations", Status: 200},
		{Method: "POST", Path: "/api/billing/statements", Status: 400},
	})
}
