package store

import (
	"context"
	"strings"
	"time"
	_ "time/tzdata"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MasterInput struct {
	Code         string        `json:"code"`
	Name         string        `json:"name"`
	Address      string        `json:"address"`
	Timezone     string        `json:"timezone"`
	Client       bson.ObjectID `json:"clientId"`
	Type         bson.ObjectID `json:"machineTypeId"`
	PurchaseDate string        `json:"purchaseDate"`
	Make         string        `json:"make"`
	Model        string        `json:"model"`
	Serial       string        `json:"serialNumber"`
	ServiceHours int64         `json:"serviceIntervalHours"`
	MaxMinutes   int64         `json:"maxRunMinutes"`
	Role         bson.ObjectID `json:"roleId"`
	User         bson.ObjectID `json:"userId"`
	Scope        string        `json:"scope"`
	Target       bson.ObjectID `json:"scopeId"`
}

// Master-data administration and access grants are restricted to explicit company-wide authority.
func (s *Store) CreateMaster(ctx context.Context, u Identity, kind string, in MasterInput) (bson.ObjectID, error) {
	id := bson.NewObjectID()
	if !u.allows(ManagePermission, bson.NilObjectID, bson.NilObjectID) {
		return id, ErrScope
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Code = strings.TrimSpace(in.Code)
	if kind != "role_assignments" && (in.Name == "" || kind != "machine_types" && in.Code == "") {
		return id, bad("name and code are required")
	}
	var doc any
	switch kind {
	case "clients":
		doc = schema.Client{ID: id, Code: in.Code, Name: in.Name, Active: true}
	case "sites":
		if err := s.exists(ctx, "clients", in.Client); err != nil {
			return id, err
		}
		if _, err := time.LoadLocation(in.Timezone); err != nil || in.Timezone == "" {
			return id, bad("choose an IANA timezone")
		}
		doc = schema.Site{ID: id, ClientID: in.Client, Code: in.Code, Name: in.Name, Address: in.Address, Timezone: in.Timezone, Active: true}
	case "warehouses":
		doc = schema.Warehouse{ID: id, Code: in.Code, Name: in.Name, Address: in.Address}
	case "machine_types":
		if in.ServiceHours < 0 || in.MaxMinutes < 0 {
			return id, bad("thresholds must be positive or zero to disable")
		}
		doc = schema.MachineType{ID: id, Name: in.Name, ServiceHours: in.ServiceHours, MaxRunMinutes: in.MaxMinutes}
	case "machines":
		if err := s.exists(ctx, "machine_types", in.Type); err != nil {
			return id, err
		}
		if _, err := time.Parse(time.DateOnly, in.PurchaseDate); err != nil {
			return id, bad("use YYYY-MM-DD for purchase date")
		}
		doc = schema.Machine{ID: id, TypeID: in.Type, AssetCode: in.Code, Name: in.Name, PurchaseDate: in.PurchaseDate, Make: in.Make, Model: in.Model, Serial: in.Serial}
	case "role_assignments":
		if err := s.exists(ctx, "users", in.User); err != nil {
			return id, err
		}
		if err := s.exists(ctx, "roles", in.Role); err != nil {
			return id, err
		}
		targets := map[string]string{"site": "sites", "client": "clients", "warehouse": "warehouses"}
		target, scoped := targets[in.Scope]
		if scoped {
			if err := s.exists(ctx, target, in.Target); err != nil {
				return id, err
			}
		} else if in.Scope != "company" || !in.Target.IsZero() {
			return id, bad("invalid scope or target")
		}
		doc = schema.Assignment{ID: id, Role: in.Role, User: in.User, Scope: in.Scope, Target: in.Target}
	default:
		return id, ErrCollectionMissing
	}
	_, err := s.db.Collection(kind).InsertOne(ctx, doc)
	if mongo.IsDuplicateKeyError(err) {
		return id, ErrConflict
	}
	return id, err
}

func (s *Store) MachineTypes(ctx context.Context, u Identity) ([]schema.MachineType, error) {
	if !u.allows(ManagePermission, bson.NilObjectID, bson.NilObjectID) {
		return nil, ErrScope
	}
	cur, err := s.db.Collection("machine_types").Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []schema.MachineType{}
	for cur.Next(ctx) {
		var row schema.MachineType
		if err := cur.Decode(&row); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, cur.Err()
}

func (s *Store) SetMachineTypeServiceHours(ctx context.Context, u Identity, id bson.ObjectID, hours int64) (schema.MachineType, error) {
	var row schema.MachineType
	if !u.allows(ManagePermission, bson.NilObjectID, bson.NilObjectID) {
		return row, ErrScope
	}
	if hours < 0 {
		return row, bad("thresholds must be positive or zero to disable")
	}
	err := s.db.Collection("machine_types").FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"service_interval_hours": hours}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&row)
	if err == mongo.ErrNoDocuments {
		return row, ErrRecordMissing
	}
	return row, err
}
