package store

import (
	"context"
	"errors"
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

type Transfer struct {
	Machine   bson.ObjectID `json:"machineId"`
	Site      bson.ObjectID `json:"siteId"`
	Warehouse bson.ObjectID `json:"warehouseId"`
	From      time.Time     `json:"from"`
	Custody   string        `json:"custody"`
}

const ManagePermission = "machine.catalog.manage"

type RateChange struct {
	Client    bson.ObjectID `json:"clientId"`
	Type      bson.ObjectID `json:"machineTypeId"`
	From      time.Time     `json:"from"`
	Until     *time.Time    `json:"until"`
	Hourly    string        `json:"hourly"`
	Agreement string        `json:"agreement"`
}

type allocation struct {
	Machine   schema.Machine
	Placement schema.Placement
	Site      schema.Site
	Client    schema.Client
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

func (s *Store) AddRate(ctx context.Context, u Identity, c RateChange) error {
	if !u.allows(ManagePermission, c.Client, bson.NilObjectID) {
		return ErrScope
	}
	hourly, err := bson.ParseDecimal128(c.Hourly)
	if err != nil || hourly.IsNaN() || hourly.IsInf() != 0 || strings.HasPrefix(hourly.String(), "-") || c.From.IsZero() || (c.Until != nil && !c.Until.After(c.From)) || strings.TrimSpace(c.Agreement) == "" {
		return bad("invalid hourly rate, agreement or effective period")
	}
	if err = s.exists(ctx, "clients", c.Client); err != nil {
		return err
	}
	if err = s.exists(ctx, "machine_types", c.Type); err != nil {
		return err
	}
	return s.appendPeriod(ctx, "client_machine_rates", "versions", bson.M{"client_id": c.Client, "machine_type_id": c.Type}, bson.M{"currency": "INR"}, c.From, schema.Rate{ID: bson.NewObjectID(), From: c.From, Until: c.Until, Hourly: hourly, Agreement: c.Agreement})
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
