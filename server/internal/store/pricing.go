package store

import (
	"context"
	"errors"
	"time"

	"collectionmanager/internal/pricing"
	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func (s *Store) price(ctx context.Context, run *schema.Session, end time.Time) error {
	var card schema.RateCard
	err := s.db.Collection("client_machine_rates").FindOne(ctx, bson.M{"client_id": run.Client, "machine_type_id": run.Type}).Decode(&card)
	if errors.Is(err, mongo.ErrNoDocuments) {
		card.Currency = "INR"
	} else if err != nil {
		return err
	}
	return pricing.Apply(run, end, card)
}
