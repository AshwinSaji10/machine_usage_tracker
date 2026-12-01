package catalog_test

import (
	"testing"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/store"
)

func TestRoutePermissions(t *testing.T) {
	testutil.CheckCompanyProtectedRoutes(t, store.ManagePermission, []testutil.RouteCase{
		{Method: "POST", Path: "/api/catalog/rates", Status: 400},
		{Method: "POST", Path: "/api/catalog/transfers", Status: 400},
		{Method: "POST", Path: "/api/catalog/master/sites", Status: 400},
		{Method: "GET", Path: "/api/catalog/machine-types", Status: 200},
		{Method: "PATCH", Path: "/api/catalog/machine-types/000000000000000000000000", Status: 400},
	})
}
