package store

import (
	"collectionmanager/internal/schema"
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"strings"
	"time"
)

type ServiceMeter struct {
	Machine  bson.ObjectID `json:"machineId"`
	Name     string        `json:"name"`
	Lifetime int64         `json:"lifetimeSeconds"`
	Since    int64         `json:"sinceServiceSeconds"`
	Interval int64         `json:"intervalHours"`
	Due      bool          `json:"due"`
	Last     *time.Time    `json:"lastService,omitempty"`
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

func (s *Store) Service(ctx context.Context, u Identity, m bson.ObjectID, notes string) (schema.Service, error) {
	entry := schema.Service{ID: bson.NewObjectID(), Machine: m, At: time.Now().UTC(), By: u.ID, Notes: strings.TrimSpace(notes)}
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
	_, err = s.db.Collection("maintenance_services").InsertOne(ctx, entry)
	return entry, err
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
		meter := ServiceMeter{Machine: m.ID, Name: m.Name, Interval: typ.ServiceHours}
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
	return out, machines.Err()
}
