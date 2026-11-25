package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Transfer struct {
	Machine   bson.ObjectID `json:"machineId"`
	Site      bson.ObjectID `json:"siteId"`
	Warehouse bson.ObjectID `json:"warehouseId"`
	From      time.Time     `json:"from"`
	Custody   string        `json:"custody"`
}

func (s *Store) Transfer(ctx context.Context, u Identity, t Transfer) error {
	// Transfers can cross client boundaries and require company-wide custody authority.
	if !u.allows(ManagePermission, bson.NilObjectID, bson.NilObjectID) {
		return ErrScope
	}
	if t.Site.IsZero() == t.Warehouse.IsZero() || t.From.IsZero() || strings.TrimSpace(t.Custody) == "" {
		return bad("provide one destination, effective time and custody details")
	}
	if err := s.exists(ctx, "machines", t.Machine); err != nil {
		return err
	}
	var err error
	if t.Site.IsZero() {
		err = s.exists(ctx, "warehouses", t.Warehouse)
	} else {
		err = s.exists(ctx, "sites", t.Site)
	}
	if err != nil {
		return err
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	err = s.db.Collection("machine_sessions").FindOne(ctx, bson.M{"machine_id": t.Machine, "$or": bson.A{bson.M{"stopped_at": bson.M{"$exists": false}}, bson.M{"stopped_at": bson.M{"$gt": t.From}}}}).Err()
	if err == nil {
		return bad("stop the machine and transfer after its recorded work")
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}
	return s.appendPeriod(ctx, "machine_deployments", "periods", bson.M{"_id": t.Machine}, nil, t.From, schema.Placement{ID: bson.NewObjectID(), Site: t.Site, Warehouse: t.Warehouse, From: t.From, Custody: t.Custody})
}
