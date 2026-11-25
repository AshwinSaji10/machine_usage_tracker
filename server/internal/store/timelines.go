package store

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Append with a conditional upsert. The identity index prevents parallel writers
// from creating alternative timelines for the same machine or agreement.
func (s *Store) appendPeriod(ctx context.Context, coll, field string, filter, defaults bson.M, from time.Time, entry any) error {
	filter[field+".from"] = bson.M{"$not": bson.M{"$gte": from}}
	update := bson.M{"$push": bson.M{field: entry}}
	if len(defaults) > 0 {
		update["$setOnInsert"] = defaults
	}
	_, err := s.db.Collection(coll).UpdateOne(ctx, filter, update, options.UpdateOne().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return ErrConflict
	}
	return err
}
