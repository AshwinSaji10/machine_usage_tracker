package testutil

import (
	"testing"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type RouteCase struct {
	Method string
	Path   string
	Status int // Expected with the feature permission and an unknown JSON field.
}

// CheckProtectedRoutes exercises the production mux before and after a permission change.
func CheckProtectedRoutes(t *testing.T, permission string, routes []RouteCase) {
	t.Helper()
	app := NewOperatorApp(t)
	const body = `{"unexpected":true}`
	for _, route := range routes {
		app.Request(t, route.Method, route.Path, body, 401)
	}
	app.Login(t)
	for _, route := range routes {
		app.Request(t, route.Method, route.Path, body, 403)
	}
	var p schema.Permission
	if err := app.Database.Collection("permissions").FindOne(app.Context, bson.M{"code": permission}).Decode(&p); err != nil {
		t.Fatal(err)
	}
	// This database contains only the fixture operator's role.
	if _, err := app.Database.Collection("roles").UpdateOne(app.Context, bson.M{"role_name": "Machine Operator / Janitor"}, bson.M{"$addToSet": bson.M{"permissions": p.ID.Hex()}}); err != nil {
		t.Fatal(err)
	}
	for _, route := range routes {
		app.Request(t, route.Method, route.Path, body, route.Status)
	}
}
