package store

import (
	"errors"
	"fmt"
	"sync"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/mongo"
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

func New(db *mongo.Database) *Store { return &Store{db: db} }

func bad(msg string) error { return fmt.Errorf("%w: %s", ErrInvalidRecord, msg) }
