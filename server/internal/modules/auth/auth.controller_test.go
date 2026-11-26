package auth_test

import (
	"strings"
	"testing"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestAmbiguousLoginEmails(t *testing.T) {
	ctx, db := testutil.Database(t)
	for _, email := range []string{"same@example.test", " SAME@example.test "} {
		if _, err := db.Collection("users").InsertOne(ctx, bson.M{"name": "Same", "email": email}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.New(db).Initialize(ctx); err == nil || !strings.Contains(err.Error(), "duplicate login email") {
		t.Fatalf("expected duplicate email diagnostic, got %v", err)
	}
}
