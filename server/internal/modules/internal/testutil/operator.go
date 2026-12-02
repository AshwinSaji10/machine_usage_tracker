package testutil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"collectionmanager/internal/api"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const credentials = `{"email":" Operator@Example.test ","password":"test fixture"}`

// OperatorApp uses the production router with an isolated, provisioned operator.
type OperatorApp struct {
	Context  context.Context
	Database *mongo.Database
	Store    *store.Store
	handler  http.Handler
	cookie   *http.Cookie
}

func NewOperatorApp(t *testing.T) *OperatorApp {
	t.Helper()
	ctx, db := Database(t)
	storage := store.New(db)
	if err := storage.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.SetupOperator(ctx, "Operator@example.test", "Test Operator", "test fixture"); err != nil {
		t.Fatal(err)
	}
	return &OperatorApp{Context: ctx, Database: db, Store: storage, handler: api.New(storage, nil)}
}

func (app *OperatorApp) Request(t *testing.T, method, path, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if app.cookie != nil {
		req.AddCookie(app.cookie)
	}
	w := httptest.NewRecorder()
	app.handler.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
	}
	return w
}

func (app *OperatorApp) Login(t *testing.T) {
	t.Helper()
	w := app.Request(t, "POST", "/api/auth/login", credentials, 200)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].MaxAge <= 0 {
		t.Fatal("missing expiring HttpOnly login cookie")
	}
	app.cookie = cookies[0]
}
