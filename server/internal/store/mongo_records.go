package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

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
