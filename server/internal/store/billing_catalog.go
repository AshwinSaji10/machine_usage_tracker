package store

import (
	"context"
	"errors"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type BillingMachine struct {
	MachineOption
	WarehouseName string `json:"warehouseName,omitempty"`
}

type BillingClient struct {
	ID   bson.ObjectID `bson:"_id" json:"id"`
	Name string        `bson:"name" json:"name"`
}

type BillingCatalog struct {
	Machines []BillingMachine `json:"machines"`
	Clients  []BillingClient  `json:"clients"`
}

func (s *Store) BillingCatalog(ctx context.Context, u Identity) (BillingCatalog, error) {
	out := BillingCatalog{Machines: []BillingMachine{}, Clients: []BillingClient{}}
	if !hasPermission(u, BillingPermission) {
		return out, ErrScope
	}
	clients, err := s.db.Collection("clients").Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return out, err
	}
	defer clients.Close(ctx)
	clientNames := map[bson.ObjectID]string{}
	for clients.Next(ctx) {
		var client BillingClient
		if err := clients.Decode(&client); err != nil {
			return out, err
		}
		clientNames[client.ID] = client.Name
		if u.clientBilling(client.ID) {
			out.Clients = append(out.Clients, client)
		}
	}
	if err := clients.Err(); err != nil {
		return out, err
	}

	machines, err := s.db.Collection("machines").Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "asset_code", Value: 1}}))
	if err != nil {
		return out, err
	}
	defer machines.Close(ctx)
	now := time.Now().UTC()
	companyWide := u.allows(BillingPermission, bson.NilObjectID, bson.NilObjectID)
	for machines.Next(ctx) {
		var row BillingMachine
		if err := machines.Decode(&row.MachineOption); err != nil {
			return out, err
		}
		placement, err := s.currentPlacement(ctx, row.ID, now)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return out, err
		}
		if !placement.Site.IsZero() {
			var site schema.Site
			if err := s.db.Collection("sites").FindOne(ctx, bson.M{"_id": placement.Site}).Decode(&site); err != nil {
				return out, err
			}
			if !u.allows(BillingPermission, site.ClientID, site.ID) {
				continue
			}
			row.SiteName, row.ClientName = site.Name, clientNames[site.ClientID]
		} else {
			if !companyWide {
				continue
			}
			if !placement.Warehouse.IsZero() {
				var warehouse schema.Warehouse
				if err := s.db.Collection("warehouses").FindOne(ctx, bson.M{"_id": placement.Warehouse}).Decode(&warehouse); err != nil {
					return out, err
				}
				row.WarehouseName = warehouse.Name
			}
		}
		out.Machines = append(out.Machines, row)
	}
	return out, machines.Err()
}
