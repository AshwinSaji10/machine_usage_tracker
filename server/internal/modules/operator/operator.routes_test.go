package operator_test

import (
	"encoding/json"
	"strings"
	"testing"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestOperatorAccess(t *testing.T) {
	app := testutil.NewOperatorApp(t)
	ctx, db := app.Context, app.Database
	const machines = "/api/operator/machines"
	const me = "/api/auth/me"
	app.Request(t, "GET", machines, "", 401)
	app.Login(t)
	if _, err := db.Collection("roles").UpdateOne(ctx, bson.M{"role_name": "Machine Operator / Janitor"}, bson.M{"$set": bson.M{"role_name": "Relief operators"}}); err != nil {
		t.Fatal(err)
	}
	var list []store.MachineOption
	if err := json.Unmarshal(app.Request(t, "GET", machines, "", 200).Body.Bytes(), &list); err != nil || len(list) != 2 || list[0].AssetCode != "SCB-014" {
		t.Fatal("unexpected catalog", list, err)
	}
	var byCode store.MachineOption
	if err := json.Unmarshal(app.Request(t, "GET", machines+"/by-code?code=scb-014", "", 200).Body.Bytes(), &byCode); err != nil || byCode.AssetCode != "SCB-014" {
		t.Fatal("by-code", byCode, err)
	}
	app.Request(t, "GET", machines+"/by-code?code=MISSING", "", 404)
	if _, err := db.Collection("machines").DeleteMany(ctx, bson.M{}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(app.Request(t, "GET", machines, "", 200).Body.String()); got != "[]" {
		t.Fatal(got)
	}
	if _, err := db.Collection("users").UpdateOne(ctx, bson.M{"email": "operator@example.test"}, bson.M{"$unset": bson.M{"role": ""}}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Collection("role_assignments").DeleteMany(ctx, bson.M{}); err != nil {
		t.Fatal(err)
	}
	app.Request(t, "GET", machines, "", 403)
	if strings.Contains(app.Request(t, "GET", me, "", 200).Body.String(), store.OperatePermission) {
		t.Fatal("revoked permission still visible")
	}
	app.Request(t, "POST", "/api/auth/logout", "", 204)
	app.Login(t)
	app.Request(t, "GET", machines, "", 403)
}
