package auth_test

import (
	"strings"
	"testing"
	"time"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestSessionLifecycle(t *testing.T) {
	app := testutil.NewOperatorApp(t)
	const me = "/api/auth/me"
	app.Request(t, "GET", me, "", 401)
	if _, err := app.Store.SetupOperator(app.Context, "Operator@example.test", "Test Operator", "ignored second password"); err != nil {
		t.Fatal(err)
	}
	app.Request(t, "POST", "/api/auth/login", `{"email":"operator@example.test","password":"wrong"}`, 401)
	app.Login(t)
	body := app.Request(t, "GET", me, "", 200).Body.String()
	if !strings.Contains(body, store.OperatePermission) || strings.Contains(body, "password") {
		t.Fatal("unexpected current-user permissions or fields")
	}
	app.Request(t, "POST", "/api/auth/logout", "", 204)
	app.Request(t, "GET", me, "", 401)
	app.Login(t)
	if _, err := app.Database.Collection("login_sessions").UpdateMany(app.Context, bson.M{}, bson.M{"$set": bson.M{"expires_at": time.Now().Add(-time.Minute)}}); err != nil {
		t.Fatal(err)
	}
	app.Request(t, "GET", me, "", 401)
}
