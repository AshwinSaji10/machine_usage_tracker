package store

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	ErrCollectionMissing = errors.New("Collection not found.")
	ErrInvalidName       = errors.New("Collection name " + schema.NameRule + ".")
	ErrRecordMissing     = mongo.ErrNoDocuments
	ErrInvalidRecord     = errors.New("Invalid record")
	ErrRecordInUse       = errors.New("Record is in use")
)

type Store struct {
	db *mongo.Database
	// Serialize reference checks and writes across requests to this app's local server.
	writes sync.Mutex
}

var ErrConflict = errors.New("conflict")

func New(db *mongo.Database) *Store { return &Store{db: db} }

func bad(msg string) error { return fmt.Errorf("%w: %s", ErrInvalidRecord, msg) }

func (s *Store) exists(ctx context.Context, collection string, id bson.ObjectID) error {
	return s.db.Collection(collection).FindOne(ctx, bson.M{"_id": id}, options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
}

func (s *Store) seedRecord(ctx context.Context, coll string, filter, fields bson.M) (bson.ObjectID, error) {
	var result struct {
		ID bson.ObjectID `bson:"_id"`
	}
	err := s.db.Collection(coll).FindOneAndUpdate(ctx, filter, bson.M{"$setOnInsert": fields}, options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&result)
	return result.ID, err
}
