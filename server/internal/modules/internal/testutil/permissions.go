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
	checkProtectedRoutes(t, permission, routes, false)
}

func CheckCompanyProtectedRoutes(t *testing.T, permission string, routes []RouteCase) {
	checkProtectedRoutes(t, permission, routes, true)
}

func checkProtectedRoutes(t *testing.T, permission string, routes []RouteCase, companyWide bool) {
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
	if companyWide {
		var assigned schema.Assignment
		if err := app.Database.Collection("role_assignments").FindOne(app.Context, bson.M{}).Decode(&assigned); err != nil {
			t.Fatal(err)
		}
		_, err := app.Database.Collection("role_assignments").InsertOne(app.Context, schema.Assignment{
			ID: bson.NewObjectID(), User: assigned.User, Role: assigned.Role, Scope: "company",
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, route := range routes {
		app.Request(t, route.Method, route.Path, body, route.Status)
	}
}
