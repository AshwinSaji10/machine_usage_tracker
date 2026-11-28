package store

import (
	"context"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// BillingEscalations returns open sessions escalated to billing for resolution.
func (s *Store) BillingEscalations(ctx context.Context, u Identity) ([]schema.Session, error) {
	filter := u.scopeFilter(BillingPermission)
	filter["flags"] = EscalatedFlag
	filter["status"] = bson.M{"$nin": bson.A{"approved", "rejected"}}
	cur, err := s.db.Collection("machine_sessions").Find(
		ctx,
		filter,
		options.Find().SetSort(bson.D{{Key: "started_at", Value: 1}, {Key: "_id", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var rows []schema.Session
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []schema.Session{}
	}
	return rows, nil
}

func (s *Store) BillingSession(ctx context.Context, u Identity, id string) (schema.Session, error) {
	filter := u.scopeFilter(BillingPermission)
	filter["_id"] = id
	var row schema.Session
	err := s.db.Collection("machine_sessions").FindOne(ctx, filter).Decode(&row)
	if err == nil && row.Stop == nil {
		err = s.price(ctx, &row, time.Now())
	}
	return row, err
}
