package store

import (
	"collectionmanager/internal/schema"
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"time"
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
	var history schema.Deployments
	if err := s.db.Collection("machine_deployments").FindOne(ctx, bson.M{"_id": id}).Decode(&history); err != nil {
		return a, err
	}
	for _, p := range history.Periods {
		if p.From.After(at) {
			break
		}
		a.Placement = p
	}
	if a.Placement.Site.IsZero() || a.Machine.TypeID.IsZero() {
		return a, mongo.ErrNoDocuments
	}
	if err := s.db.Collection("sites").FindOne(ctx, bson.M{"_id": a.Placement.Site}).Decode(&a.Site); err != nil {
		return a, err
	}
	err := s.db.Collection("clients").FindOne(ctx, bson.M{"_id": a.Site.ClientID}).Decode(&a.Client)
	return a, err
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
