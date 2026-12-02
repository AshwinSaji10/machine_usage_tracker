package store

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ServiceMeter struct {
	Machine       bson.ObjectID `json:"machineId"`
	Name          string        `json:"name"`
	AssetCode     string        `json:"assetCode"`
	SiteName      string        `json:"siteName,omitempty"`
	WarehouseName string        `json:"warehouseName,omitempty"`
	TypeName      string        `json:"typeName,omitempty"`
	Lifetime      int64         `json:"lifetimeSeconds"`
	Since         int64         `json:"sinceServiceSeconds"`
	Interval      int64         `json:"intervalHours"`
	Due           bool          `json:"due"`
	Last          *time.Time    `json:"lastService,omitempty"`
}

const MyServiceHistoryPageSize = 10

type ServiceHistoryEntry struct {
	ID        bson.ObjectID `json:"id"`
	Machine   bson.ObjectID `json:"machineId"`
	At        time.Time     `json:"servicedAt"`
	By        bson.ObjectID `json:"servicedBy"`
	ByName    string        `json:"servicedByName,omitempty"`
	Notes     string        `json:"notes"`
	ImageURLs []string      `json:"imageUrls,omitempty"`
}

type MyServiceHistoryRow struct {
	ID            bson.ObjectID `json:"id"`
	Machine       bson.ObjectID `json:"machineId"`
	MachineName   string        `json:"machineName"`
	AssetCode     string        `json:"assetCode"`
	SiteName      string        `json:"siteName,omitempty"`
	WarehouseName string        `json:"warehouseName,omitempty"`
	TypeName      string        `json:"typeName,omitempty"`
	At            time.Time     `json:"servicedAt"`
	Notes         string        `json:"notes"`
	ImageURLs     []string      `json:"imageUrls,omitempty"`
}

type MyServiceHistoryPage struct {
	AsOf     time.Time             `json:"asOf"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"pageSize"`
	Count    int64                 `json:"count"`
	Rows     []MyServiceHistoryRow `json:"rows"`
}

func (s *Store) Service(ctx context.Context, u Identity, id, m bson.ObjectID, notes string, imageURLs []string) (schema.Service, error) {
	if id.IsZero() {
		id = bson.NewObjectID()
	}
	entry := schema.Service{
		ID:        id,
		Machine:   m,
		At:        time.Now().UTC(),
		By:        u.ID,
		Notes:     strings.TrimSpace(notes),
		ImageURLs: imageURLs,
	}
	allowed, err := s.canService(ctx, u, m, entry.At)
	if err != nil {
		return entry, err
	}
	if !allowed {
		return entry, ErrScope
	}
	if entry.Notes == "" {
		return entry, bad("describe the service performed")
	}
	if len(entry.ImageURLs) > schema.MaxServiceImages {
		return entry, bad("at most 6 service images are allowed")
	}
	if len(entry.ImageURLs) == 0 {
		entry.ImageURLs = nil
	}
	_, err = s.db.Collection("maintenance_services").InsertOne(ctx, entry)
	return entry, err
}

func (s *Store) ServiceHistory(ctx context.Context, u Identity, machine bson.ObjectID) ([]ServiceHistoryEntry, error) {
	allowed, err := s.canService(ctx, u, machine, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrScope
	}
	cur, err := s.db.Collection("maintenance_services").Find(ctx, bson.M{"machine_id": machine}, options.Find().SetSort(bson.D{{Key: "serviced_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []ServiceHistoryEntry{}
	names := map[bson.ObjectID]string{}
	for cur.Next(ctx) {
		var row schema.Service
		if err := cur.Decode(&row); err != nil {
			return nil, err
		}
		entry := ServiceHistoryEntry{ID: row.ID, Machine: row.Machine, At: row.At, By: row.By, Notes: row.Notes, ImageURLs: row.ImageURLs}
		if name, ok := names[row.By]; ok {
			entry.ByName = name
		} else {
			var user schema.User
			if err := s.db.Collection("users").FindOne(ctx, bson.M{"_id": row.By}).Decode(&user); err == nil {
				entry.ByName = user.Name
				names[row.By] = user.Name
			}
		}
		out = append(out, entry)
	}
	return out, cur.Err()
}

func (s *Store) MyServiceHistory(ctx context.Context, u Identity, page int) (MyServiceHistoryPage, error) {
	out := MyServiceHistoryPage{
		AsOf:     time.Now().UTC(),
		Page:     page,
		PageSize: MyServiceHistoryPageSize,
		Rows:     []MyServiceHistoryRow{},
	}
	if page < 1 {
		return out, bad("invalid page")
	}
	filter := bson.M{"serviced_by": u.ID}
	count, err := s.db.Collection("maintenance_services").CountDocuments(ctx, filter)
	if err != nil {
		return out, err
	}
	out.Count = count
	cur, err := s.db.Collection("maintenance_services").Find(
		ctx,
		filter,
		options.Find().
			SetSort(bson.D{{Key: "serviced_at", Value: -1}}).
			SetSkip(int64(page-1)*MyServiceHistoryPageSize).
			SetLimit(MyServiceHistoryPageSize),
	)
	if err != nil {
		return out, err
	}
	defer cur.Close(ctx)
	machines := map[bson.ObjectID]schema.Machine{}
	types := map[bson.ObjectID]string{}
	for cur.Next(ctx) {
		var row schema.Service
		if err := cur.Decode(&row); err != nil {
			return out, err
		}
		entry := MyServiceHistoryRow{
			ID:        row.ID,
			Machine:   row.Machine,
			At:        row.At,
			Notes:     row.Notes,
			ImageURLs: row.ImageURLs,
		}
		m, ok := machines[row.Machine]
		if !ok {
			if err := s.db.Collection("machines").FindOne(ctx, bson.M{"_id": row.Machine}).Decode(&m); err == nil {
				machines[row.Machine] = m
				ok = true
			}
		}
		if ok {
			entry.MachineName = m.Name
			entry.AssetCode = m.AssetCode
			if !m.TypeID.IsZero() {
				if name, cached := types[m.TypeID]; cached {
					entry.TypeName = name
				} else {
					var typ schema.MachineType
					if err := s.db.Collection("machine_types").FindOne(ctx, bson.M{"_id": m.TypeID}).Decode(&typ); err == nil {
						entry.TypeName = typ.Name
						types[m.TypeID] = typ.Name
					}
				}
			} else if m.Type != "" {
				entry.TypeName = m.Type
			}
		}
		siteName, warehouseName, err := s.placementLabels(ctx, row.Machine, row.At)
		if err == nil {
			entry.SiteName, entry.WarehouseName = siteName, warehouseName
		}
		out.Rows = append(out.Rows, entry)
	}
	return out, cur.Err()
}

// Merge overlapping operating intervals so one machine minute counts once, even before billing review.
func (s *Store) Meters(ctx context.Context, u Identity) ([]ServiceMeter, error) {
	now := time.Now().UTC()
	out := []ServiceMeter{}
	machines, err := s.db.Collection("machines").Find(ctx, bson.M{"machine_type_id": bson.M{"$exists": true}})
	if err != nil {
		return nil, err
	}
	defer machines.Close(ctx)
	for machines.Next(ctx) {
		var m schema.Machine
		if err := machines.Decode(&m); err != nil {
			return nil, err
		}
		allowed, err := s.canService(ctx, u, m.ID, now)
		if errors.Is(err, mongo.ErrNoDocuments) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		var typ schema.MachineType
		if err = s.db.Collection("machine_types").FindOne(ctx, bson.M{"_id": m.TypeID}).Decode(&typ); err != nil {
			return nil, err
		}
		meter := ServiceMeter{Machine: m.ID, Name: m.Name, AssetCode: m.AssetCode, TypeName: typ.Name, Interval: typ.ServiceHours}
		siteName, warehouseName, labelErr := s.placementLabels(ctx, m.ID, now)
		if labelErr != nil && !errors.Is(labelErr, mongo.ErrNoDocuments) {
			return nil, labelErr
		}
		meter.SiteName = siteName
		meter.WarehouseName = warehouseName
		var svc schema.Service
		err = s.db.Collection("maintenance_services").FindOne(ctx, bson.M{"machine_id": m.ID}, options.FindOne().SetSort(bson.D{{Key: "serviced_at", Value: -1}})).Decode(&svc)
		if err == nil {
			meter.Last = &svc.At
		} else if !errors.Is(err, mongo.ErrNoDocuments) {
			return nil, err
		}
		cur, err := s.db.Collection("machine_sessions").Find(ctx, bson.M{"machine_id": m.ID, "status": bson.M{"$ne": "rejected"}}, options.Find().SetSort(bson.D{{Key: "started_at", Value: 1}}))
		if err != nil {
			return nil, err
		}
		var through time.Time
		for cur.Next(ctx) {
			var r schema.Session
			if err := cur.Decode(&r); err != nil {
				cur.Close(ctx)
				return nil, err
			}
			from := r.Start
			if through.After(from) {
				from = through
			}
			to := now
			if r.Stop != nil {
				to = *r.Stop
			}
			if !to.After(from) {
				continue
			}
			meter.Lifetime += int64(to.Sub(from) / time.Second)
			through = to
			if svc.At.After(from) {
				from = svc.At
			}
			if to.After(from) {
				meter.Since += int64(to.Sub(from) / time.Second)
			}
		}
		err = cur.Err()
		cur.Close(ctx)
		if err != nil {
			return nil, err
		}
		meter.Due = meter.Interval > 0 && meter.Since >= meter.Interval*3600
		out = append(out, meter)
	}
	if err := machines.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Due != out[j].Due {
			return out[i].Due
		}
		if out[i].SiteName != out[j].SiteName {
			return out[i].SiteName < out[j].SiteName
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func (s *Store) canService(ctx context.Context, u Identity, m bson.ObjectID, at time.Time) (bool, error) {
	var d schema.Deployments
	if err := s.db.Collection("machine_deployments").FindOne(ctx, bson.M{"_id": m}).Decode(&d); err != nil {
		return false, err
	}
	for i := len(d.Periods) - 1; i >= 0; i-- {
		p := d.Periods[i]
		if p.From.After(at) {
			continue
		}
		if !p.Warehouse.IsZero() {
			for _, g := range u.Grants {
				if g.Permission == ServicePermission && (g.Scope == "company" || g.Scope == "warehouse" && g.Target == p.Warehouse) {
					return true, nil
				}
			}
			return false, nil
		}
		var site schema.Site
		err := s.db.Collection("sites").FindOne(ctx, bson.M{"_id": p.Site}).Decode(&site)
		return u.allows(ServicePermission, site.ClientID, site.ID), err
	}
	return false, nil
}

func (s *Store) placementLabels(ctx context.Context, machine bson.ObjectID, at time.Time) (siteName, warehouseName string, err error) {
	a, err := s.allocation(ctx, machine, at)
	if errors.Is(err, mongo.ErrNoDocuments) {
		var d schema.Deployments
		if findErr := s.db.Collection("machine_deployments").FindOne(ctx, bson.M{"_id": machine}).Decode(&d); findErr != nil {
			return "", "", findErr
		}
		for i := len(d.Periods) - 1; i >= 0; i-- {
			p := d.Periods[i]
			if p.From.After(at) {
				continue
			}
			if !p.Warehouse.IsZero() {
				var w schema.Warehouse
				if err := s.db.Collection("warehouses").FindOne(ctx, bson.M{"_id": p.Warehouse}).Decode(&w); err != nil {
					return "", "", err
				}
				return "", w.Name, nil
			}
		}
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	return a.Site.Name, "", nil
}
