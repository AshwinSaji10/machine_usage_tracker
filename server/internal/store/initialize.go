package store

import (
	"context"
	"errors"
	"fmt"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (s *Store) Initialize(ctx context.Context) error {
	db := s.db
	meta := db.Collection("_manager")
	marker := bson.M{"_id": "initialized"}
	var state struct {
		Version int `bson:"version"`
	}
	err := meta.FindOne(ctx, marker).Decode(&state)
	empty := errors.Is(err, mongo.ErrNoDocuments)
	if err != nil && !empty {
		return err
	}

	seen := map[string]bool{}
	for _, c := range schema.Collections() {
		if seen[c.Name] {
			return fmt.Errorf("duplicate Go collection definition %q", c.Name)
		}
		seen[c.Name] = true
		if err := c.Validate(); err != nil {
			return fmt.Errorf("invalid Go schema for %q: %w", c.Name, err)
		}
		if err := s.applySchema(ctx, c, state.Version < 3); err != nil {
			return fmt.Errorf("apply schema for %q: %w", c.Name, err)
		}
	}
	if err := s.initializeOperatorAccess(ctx); err != nil {
		return err
	}
	if err := s.initializeTracking(ctx); err != nil {
		return err
	}
	if state.Version < 3 {
		_, err = meta.UpdateOne(ctx, marker, bson.M{"$max": bson.M{"version": 3}}, options.UpdateOne().SetUpsert(true))
		return err
	}
	return nil
}

// Install the code-defined rules before serving requests, including on existing databases.
func (s *Store) applySchema(ctx context.Context, c schema.Collection, upgradeLegacy bool) error {
	rules := validator(c)
	err := s.db.CreateCollection(ctx, c.Name, options.CreateCollection().SetValidator(rules))
	var cmd mongo.CommandError
	if err != nil && (!errors.As(err, &cmd) || !cmd.HasErrorCode(48)) {
		return err
	}
	if err := s.db.RunCommand(ctx, bson.D{
		{Key: "collMod", Value: c.Name},
		{Key: "validator", Value: rules},
		{Key: "validationLevel", Value: "strict"},
		{Key: "validationAction", Value: "error"},
	}).Err(); err != nil {
		return err
	}

	collection := s.db.Collection(c.Name)
	if upgradeLegacy && c.Name == "users" {
		// Renaming is atomic per record. Leave ambiguous or incompatible data for an explicit migration.
		_, err := collection.UpdateMany(ctx,
			bson.M{"phone": bson.M{"$type": "string"}, "phone_number": bson.M{"$exists": false}},
			bson.M{"$rename": bson.M{"phone": "phone_number"}})
		if err != nil {
			return fmt.Errorf("migrate users.phone to phone_number: %w", err)
		}
	}
	// collMod validates future writes only. Catch old data before an editor can discard unknown fields.
	var row struct {
		ID any `bson:"_id"`
	}
	err = collection.FindOne(ctx, bson.M{"$nor": bson.A{rules}},
		options.FindOne().SetProjection(bson.M{"_id": 1})).Decode(&row)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("record %v does not match the Go schema; migrate its fields before restarting", row.ID)
}
