package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"collectionmanager/internal/api"
	"collectionmanager/internal/schema"
	"collectionmanager/internal/store"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func request(t *testing.T, h http.Handler, method, path, body string, want int) string {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
	}
	return w.Body.String()
}

func TestSchemaIsReadOnly(t *testing.T) {
	h := api.LegacyTestHandler(store.New(nil))
	base := "/api/collections"
	body := request(t, h, "GET", base, "", 200)
	expected, err := json.Marshal(schema.Collections())
	if err != nil || strings.TrimSpace(body) != string(expected) {
		t.Fatal(body)
	}
	request(t, h, "POST", base, `{"name":"custom","fields":[{"name":"x","type":"text"}]}`, 405)
	request(t, h, "DELETE", base+"/users", "", 404)
	request(t, h, "POST", base+"/users/fields", `{"name":"custom","type":"text"}`, 404)
	request(t, h, "POST", base+"/unknown/records", `{}`, 404)
	request(t, h, "GET", base+"/_manager/records", "", 400)
}

func testDB(t *testing.T) (context.Context, *mongo.Database) {
	t.Helper()
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("set MONGODB_TEST_URI to run against MongoDB")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Disconnect(ctx) })
	db := client.Database("collection_manager_test_" + bson.NewObjectID().Hex())
	t.Cleanup(func() {
		if err := db.Drop(ctx); err != nil {
			t.Error(err)
		}
	})
	return ctx, db
}

func TestMongoCRUD(t *testing.T) {
	ctx, db := testDB(t)
	storage := store.New(db)
	if err := storage.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	h := api.LegacyTestHandler(storage)
	records := "/api/collections/users/records"
	request(t, h, "POST", records, `{"name":"A"}`, 400)
	request(t, h, "POST", records, `{"name":"A","email":"a","phone_number":123}`, 400)
	request(t, h, "POST", records, `{"name":"A","email":"a","password":"example","custom":true}`, 400)
	request(t, h, "POST", records, `{"name":"A","email":"a"}`, 400)
	doc := request(t, h, "POST", records, `{"name":"A","email":"a","password":" first password "}`, 201)
	var row struct {
		ID string `json:"_id"`
	}
	if err := json.Unmarshal([]byte(doc), &row); err != nil || row.ID == "" {
		t.Fatal(doc)
	}
	path := records + "/" + row.ID
	id, err := bson.ObjectIDFromHex(row.ID)
	if err != nil {
		t.Fatal(err)
	}
	readHash := func() string {
		t.Helper()
		var stored bson.M
		if err := db.Collection("users").FindOne(ctx, bson.M{"_id": id}).Decode(&stored); err != nil {
			t.Fatal(err)
		}
		hash, ok := stored["password_hash"].(string)
		if _, plain := stored["password"]; plain || !ok {
			t.Fatal("invalid stored password fields")
		}
		return hash
	}
	firstHash := readHash()
	if bcrypt.CompareHashAndPassword([]byte(firstHash), []byte(" first password ")) != nil {
		t.Fatal("stored hash does not verify the exact input")
	}
	request(t, h, "HEAD", path, "", 200)
	request(t, h, "PUT", path, `{"name":"A","email":"a","custom":"value"}`, 400)
	request(t, h, "PUT", path, `{"name":"A","email":"a","phone_number":"+01 234"}`, 200)
	if readHash() != firstHash {
		t.Fatal("profile edit changed the password hash")
	}
	if got := request(t, h, "GET", path, "", 200); !strings.Contains(got, `"phone_number":"+01 234"`) {
		t.Fatal(got)
	}
	for _, field := range []string{`"password":null`, `"password":""`, `"password":"  "`, `"password":42`,
		`"password":"` + strings.Repeat("é", 37) + `"`, `"password_hash":"forged"`} {
		body := `{"name":"A","email":"a",` + field + `}`
		request(t, h, "POST", records, body, 400)
		request(t, h, "PUT", path, body, 400)
	}
	if readHash() != firstHash {
		t.Fatal("rejected edit changed the password hash")
	}
	nextPassword := strings.Repeat("é", 36)
	updated := request(t, h, "PUT", path, `{"name":"A","email":"a","password":"`+nextPassword+`"}`, 200)
	nextHash := readHash()
	if nextHash == firstHash || bcrypt.CompareHashAndPassword([]byte(nextHash), []byte(nextPassword)) != nil {
		t.Fatal("password change did not store the new hash")
	}
	for _, response := range []string{doc, updated, request(t, h, "GET", path, "", 200), request(t, h, "GET", records, "", 200)} {
		if strings.Contains(response, "password") || strings.Contains(response, nextPassword) ||
			strings.Contains(response, firstHash) || strings.Contains(response, nextHash) {
			t.Fatal("user response exposed credentials")
		}
	}
	request(t, h, "DELETE", path, "", 204)
	request(t, h, "GET", path, "", 404)

	request(t, h, "GET", "/api/collections/locations/records", "", 404)

}

func TestUpgradeExistingDatabase(t *testing.T) {
	ctx, db := testDB(t)
	users := db.Collection("users")
	if _, err := db.Collection("_manager").InsertOne(ctx, bson.M{"_id": "initialized", "version": 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Collection("custom").InsertOne(ctx, bson.M{"keep": true}); err != nil {
		t.Fatal(err)
	}
	id := bson.NewObjectID()
	if _, err := users.InsertOne(ctx, bson.M{"_id": id, "name": "A", "email": "a", "phone": "+01 234"}); err != nil {
		t.Fatal(err)
	}
	storage := store.New(db)
	for range 2 {
		if err := storage.Initialize(ctx); err != nil {
			t.Fatal(err)
		}
	}
	h := api.LegacyTestHandler(storage)
	doc := request(t, h, "GET", "/api/collections/users/records/"+id.Hex(), "", 200)
	if !strings.Contains(doc, `"phone_number":"+01 234"`) || strings.Contains(doc, `"phone":`) {
		t.Fatal(doc)
	}
	path := "/api/collections/users/records/" + id.Hex()
	request(t, h, "PUT", path, `{"name":"$name","email":"a"}`, 200)
	if err := users.FindOne(ctx, bson.M{"_id": id, "name": "$name", "password_hash": bson.M{"$exists": false}, "phone_number": bson.M{"$exists": false}}).Err(); err != nil {
		t.Fatal("legacy edit did not preserve replacement semantics:", err)
	}
	request(t, h, "PUT", path, `{"name":"A","email":"a","password":"legacy example"}`, 200)
	var user schema.User
	if err := users.FindOne(ctx, bson.M{"_id": id}).Decode(&user); err != nil || user.PasswordHash == nil ||
		bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte("legacy example")) != nil {
		t.Fatal("could not set a legacy user's first password")
	}
	request(t, h, "GET", "/api/collections/custom/records", "", 404)
	if err := db.Collection("custom").FindOne(ctx, bson.M{"keep": true}).Err(); err != nil {
		t.Fatal(err)
	}
	_, err := users.InsertOne(ctx, bson.M{"name": "A", "email": "a", "undeclared": true})
	var writeErr mongo.WriteException
	if !errors.As(err, &writeErr) || !writeErr.HasErrorCode(121) {
		t.Fatalf("expected MongoDB validation error, got %v", err)
	}
}

func TestConflictingLegacyValuesSurviveRestart(t *testing.T) {
	ctx, db := testDB(t)
	users := db.Collection("users")
	id := bson.NewObjectID()
	original := bson.M{"_id": id, "name": "A", "email": "a", "phone": "123", "phone_number": "456"}
	if _, err := users.InsertOne(ctx, original); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		err := store.New(db).Initialize(ctx)
		if err == nil || !strings.Contains(err.Error(), id.Hex()) {
			t.Fatalf("expected migration error identifying record, got %v", err)
		}
	}
	if err := users.FindOne(ctx, original).Err(); err != nil {
		t.Fatal(err)
	}
}

func TestRoleAssignments(t *testing.T) {
	ctx, db := testDB(t)
	storage := store.New(db)
	if err := storage.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	h := api.LegacyTestHandler(storage)
	const permissions = "/api/collections/permissions/records"
	const roles = "/api/collections/roles/records"
	const users = "/api/collections/users/records"
	create := func(path, body, idField string) string {
		t.Helper()
		result := request(t, h, "POST", path, body, 201)
		var record map[string]any
		if err := json.Unmarshal([]byte(result), &record); err != nil {
			t.Fatal(err)
		}
		id, ok := record[idField].(string)
		if !ok || id == "" || id != record["_id"] {
			t.Fatalf("expected generated %s in %s", idField, result)
		}
		return id
	}
	read := create(permissions, `{"permission_name":"Read reports"}`, "permission_id")
	write := create(permissions, `{"permission_name":"Write reports"}`, "permission_id")
	for _, selection := range []string{`[]`, `["invalid"]`, fmt.Sprintf(`["%s","%s"]`, read, read), fmt.Sprintf(`["%s"]`, bson.NewObjectID().Hex())} {
		request(t, h, "POST", roles, `{"role_name":"Editor","permissions":`+selection+`}`, 400)
	}
	role := create(roles, fmt.Sprintf(`{"role_name":"Editor","permissions":["%s","%s"]}`, read, write), "role_id")
	user := create(users, fmt.Sprintf(`{"name":"A","email":"a","password":"example","role":"%s"}`, role), "user_id")
	request(t, h, "PUT", users+"/"+user, fmt.Sprintf(`{"name":"A","email":"a","role":"%s"}`, read), 400)
	request(t, h, "DELETE", roles+"/"+role, "", 409)
	request(t, h, "DELETE", permissions+"/"+write, "", 409)
	if err := storage.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	if body := request(t, h, "GET", users+"/"+user, "", 200); !strings.Contains(body, `"role":"`+role+`"`) {
		t.Fatal(body)
	}
	request(t, h, "PUT", roles+"/"+role, fmt.Sprintf(`{"role_name":"Reviewer","permissions":["%s"]}`, read), 200)
	request(t, h, "DELETE", permissions+"/"+write, "", 204)
	request(t, h, "PUT", users+"/"+user, `{"name":"A","email":"a"}`, 200)
	request(t, h, "DELETE", roles+"/"+role, "", 204)
	request(t, h, "DELETE", permissions+"/"+read, "", 204)
}
