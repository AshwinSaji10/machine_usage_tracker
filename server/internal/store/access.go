package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const OperatePermission = "machine.sessions.operate"
const LoginLifetime = 12 * time.Hour

var ErrUnauthenticated = errors.New("sign in required")

type Identity struct {
	ExpiresAt   time.Time     `json:"expiresAt"`
	ID          bson.ObjectID `json:"id"`
	Name        string        `json:"name"`
	Grants      []Grant       `json:"-"`
	Permissions []string      `json:"permissions"`
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Validate all legacy addresses before changing any of them. Match the old
// address during the update so a concurrent edit cannot be overwritten.
func (s *Store) initializeOperatorAccess(ctx context.Context) error {
	users := s.db.Collection("users")
	cur, err := users.Find(ctx, bson.D{}, options.Find().SetProjection(bson.M{"email": 1}))
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	seen := map[string]bool{}
	var changes []schema.User
	for cur.Next(ctx) {
		var u schema.User
		if err := cur.Decode(&u); err != nil {
			return err
		}
		key := normalizeEmail(u.Email)
		if key == "" || seen[key] {
			return fmt.Errorf("resolve empty or duplicate login email for user %s before restarting", u.ID.Hex())
		}
		seen[key] = true
		if key != u.Email {
			changes = append(changes, u)
		}
	}
	if err := cur.Err(); err != nil {
		return err
	}
	for _, u := range changes {
		if _, err := users.UpdateOne(ctx, bson.M{"_id": u.ID, "email": u.Email}, bson.M{"$set": bson.M{"email": normalizeEmail(u.Email)}}); err != nil {
			return err
		}
	}
	for _, idx := range []struct {
		collection, key string
		opts            *options.IndexOptionsBuilder
	}{
		{"users", "email", options.Index().SetUnique(true)},
		{"machines", "asset_code", options.Index().SetUnique(true)},
		{"permissions", "code", options.Index().SetUnique(true).SetSparse(true)},
		{"login_sessions", "expires_at", options.Index().SetExpireAfterSeconds(0)},
	} {
		if _, err := s.db.Collection(idx.collection).Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: idx.key, Value: 1}}, Options: idx.opts}); err != nil {
			return fmt.Errorf("index %s.%s: %w", idx.collection, idx.key, err)
		}
	}
	return nil
}

func (s *Store) roleCodes(ctx context.Context, roleID bson.ObjectID) ([]string, error) {
	codes := []string{}
	var role schema.Role
	err := s.db.Collection("roles").FindOne(ctx, bson.M{"_id": roleID}).Decode(&role)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ids := make([]bson.ObjectID, 0, len(role.PermissionIDs))
	for _, value := range role.PermissionIDs {
		id, err := bson.ObjectIDFromHex(value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	cur, err := s.db.Collection("permissions").Find(ctx, bson.M{"_id": bson.M{"$in": ids}, "code": bson.M{"$exists": true}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var p schema.Permission
		if err := cur.Decode(&p); err != nil {
			return nil, err
		}
		if p.Code != nil {
			codes = append(codes, *p.Code)
		}
	}
	return codes, cur.Err()
}

func (s *Store) identity(ctx context.Context, user schema.User) (Identity, error) {
	result := Identity{ID: user.ID, Name: user.Name, Permissions: []string{}}
	// Legacy roles can still open the workspace; only explicit assignments grant access to data.
	if user.RoleID != nil {
		role, err := bson.ObjectIDFromHex(*user.RoleID)
		if err != nil {
			return result, err
		}
		codes, err := s.roleCodes(ctx, role)
		if err != nil {
			return result, err
		}
		result.Permissions = append(result.Permissions, codes...)
	}
	cur, err := s.db.Collection("role_assignments").Find(ctx, bson.M{"user_id": user.ID})
	if err != nil {
		return result, err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var a schema.Assignment
		if err := cur.Decode(&a); err != nil {
			return result, err
		}
		codes, err := s.roleCodes(ctx, a.Role)
		if err != nil {
			return result, err
		}
		for _, c := range codes {
			result.Grants = append(result.Grants, Grant{c, a.Scope, a.Target})
			result.Permissions = append(result.Permissions, c)
		}
	}
	slices.Sort(result.Permissions)
	result.Permissions = slices.Compact(result.Permissions)
	return result, cur.Err()
}
