package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"collectionmanager/internal/api"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestOperatorAccess(t *testing.T) {
	ctx, db := testDB(t)
	s := store.New(db)
	if err := s.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	h := api.New(s)
	var cookie *http.Cookie
	call := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	const machines = "/api/operator/machines"
	const me = "/api/auth/me"
	const login = "/api/auth/login"
	const credentials = `{"email":" Operator@Example.test ","password":"test fixture"}`
	call("GET", machines, "", 401)
	call("GET", me, "", 401)
	call("GET", "/api/collections", "", 404)
	call("POST", "/api/collections/users/records", "{}", 404)
	for _, pw := range []string{"test fixture", "ignored second password"} {
		if _, err := s.SetupOperator(ctx, "Operator@example.test", "Test Operator", pw); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Collection("roles").UpdateOne(ctx, bson.M{"role_name": "Machine Operator / Janitor"}, bson.M{"$set": bson.M{"role_name": "Relief operators"}}); err != nil {
		t.Fatal(err)
	}
	call("POST", login, `{"email":"operator@example.test","password":"wrong"}`, 401)
	w := call("POST", login, credentials, 200)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].MaxAge <= 0 {
		t.Fatal("missing expiring HttpOnly login cookie")
	}
	cookie = cookies[0]
	call("GET", "/api/supervisor/queue", "", 403)
	call("GET", "/api/supervisor/totals", "", 403)
	call("GET", "/api/supervisor/sessions/test-session", "", 403)
	call("POST", "/api/supervisor/approvals", "{}", 403)
	body := call("GET", me, "", 200).Body.String()
	if !strings.Contains(body, store.OperatePermission) || strings.Contains(body, "password") {
		t.Fatal("unexpected current-user permissions or fields")
	}
	var list []store.MachineOption
	if err := json.Unmarshal(call("GET", machines, "", 200).Body.Bytes(), &list); err != nil || len(list) != 2 || list[0].AssetCode != "SC-001" {
		t.Fatal("unexpected catalog", list, err)
	}
	if _, err := db.Collection("machines").DeleteMany(ctx, bson.M{}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(call("GET", machines, "", 200).Body.String()); got != "[]" {
		t.Fatal(got)
	}
	if _, err := db.Collection("users").UpdateOne(ctx, bson.M{"email": "operator@example.test"}, bson.M{"$unset": bson.M{"role": ""}}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Collection("role_assignments").DeleteMany(ctx, bson.M{}); err != nil {
		t.Fatal(err)
	}
	call("GET", machines, "", 403)
	if strings.Contains(call("GET", me, "", 200).Body.String(), store.OperatePermission) {
		t.Fatal("revoked permission still visible")
	}
	call("POST", "/api/auth/logout", "", 204)
	call("GET", me, "", 401)
	w = call("POST", login, credentials, 200)
	cookie = w.Result().Cookies()[0]
	call("GET", machines, "", 403)
	if _, err := db.Collection("login_sessions").UpdateMany(ctx, bson.M{}, bson.M{"$set": bson.M{"expires_at": time.Now().Add(-time.Minute)}}); err != nil {
		t.Fatal(err)
	}
	call("GET", me, "", 401)
}

func TestAmbiguousLoginEmails(t *testing.T) {
	ctx, db := testDB(t)
	for _, email := range []string{"same@example.test", " SAME@example.test "} {
		if _, err := db.Collection("users").InsertOne(ctx, bson.M{"name": "Same", "email": email}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.New(db).Initialize(ctx); err == nil || !strings.Contains(err.Error(), "duplicate login email") {
		t.Fatalf("expected duplicate email diagnostic, got %v", err)
	}
}
