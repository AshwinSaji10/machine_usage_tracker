package store

import (
	"collectionmanager/internal/schema"
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type allocation struct {
	Machine   schema.Machine
	Placement schema.Placement
	Site      schema.Site
	Client    schema.Client
}

func (s *Store) allocation(ctx context.Context, id bson.ObjectID, at time.Time) (allocation, error) {
	var a allocation
	if err := s.db.Collection("machines").FindOne(ctx, bson.M{"_id": id}).Decode(&a.Machine); err != nil {
		return a, err
	}
	var err error
	a.Placement, err = s.currentPlacement(ctx, id, at)
	if err != nil {
		return a, err
	}
	if a.Placement.Site.IsZero() || a.Machine.TypeID.IsZero() {
		return a, mongo.ErrNoDocuments
	}
	if err := s.db.Collection("sites").FindOne(ctx, bson.M{"_id": a.Placement.Site}).Decode(&a.Site); err != nil {
		return a, err
	}
	err = s.db.Collection("clients").FindOne(ctx, bson.M{"_id": a.Site.ClientID}).Decode(&a.Client)
	return a, err
}

func (s *Store) currentPlacement(ctx context.Context, machine bson.ObjectID, at time.Time) (schema.Placement, error) {
	var history schema.Deployments
	if err := s.db.Collection("machine_deployments").FindOne(ctx, bson.M{"_id": machine}).Decode(&history); err != nil {
		return schema.Placement{}, err
	}
	for i := len(history.Periods) - 1; i >= 0; i-- {
		if !history.Periods[i].From.After(at) {
			return history.Periods[i], nil
		}
	}
	return schema.Placement{}, mongo.ErrNoDocuments
}

type MachineOption struct {
	SiteName   string        `bson:"-" json:"siteName"`
	ClientName string        `bson:"-" json:"clientName"`
	ID         bson.ObjectID `bson:"_id" json:"id"`
	Name       string        `bson:"machine_name" json:"name"`
	AssetCode  string        `bson:"asset_code" json:"assetCode"`
}

func (s *Store) Machines(ctx context.Context, u Identity) ([]MachineOption, error) {
	cur, err := s.db.Collection("machines").Find(ctx, bson.M{"machine_type_id": bson.M{"$exists": true}}, options.Find().SetSort(bson.D{{Key: "asset_code", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	list := []MachineOption{}
	for cur.Next(ctx) {
		var m MachineOption
		if err := cur.Decode(&m); err != nil {
			return nil, err
		}
		a, err := s.allocation(ctx, m.ID, time.Now())
		if errors.Is(err, mongo.ErrNoDocuments) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if a.Site.Active && a.Client.Active && u.allows(OperatePermission, a.Client.ID, a.Site.ID) {
			m.SiteName = a.Site.Name
			m.ClientName = a.Client.Name
			list = append(list, m)
		}
	}
	return list, cur.Err()
}

func normalizeAssetCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(code)) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *Store) MachineByCode(ctx context.Context, u Identity, code string) (MachineOption, error) {
	needle := normalizeAssetCode(code)
	if needle == "" {
		return MachineOption{}, ErrRecordMissing
	}
	cur, err := s.db.Collection("machines").Find(ctx, bson.M{"machine_type_id": bson.M{"$exists": true}})
	if err != nil {
		return MachineOption{}, err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var m MachineOption
		if err := cur.Decode(&m); err != nil {
			return MachineOption{}, err
		}
		if normalizeAssetCode(m.AssetCode) != needle {
			continue
		}
		a, err := s.allocation(ctx, m.ID, time.Now())
		if errors.Is(err, mongo.ErrNoDocuments) {
			return MachineOption{}, ErrRecordMissing
		}
		if err != nil {
			return MachineOption{}, err
		}
		if !a.Site.Active || !a.Client.Active || !u.allows(OperatePermission, a.Client.ID, a.Site.ID) {
			return MachineOption{}, ErrRecordMissing
		}
		m.SiteName = a.Site.Name
		m.ClientName = a.Client.Name
		return m, nil
	}
	if err := cur.Err(); err != nil {
		return MachineOption{}, err
	}
	return MachineOption{}, ErrRecordMissing
}
