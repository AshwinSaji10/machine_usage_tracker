package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MachineOption struct {
	SiteName   string        `bson:"-" json:"siteName"`
	ClientName string        `bson:"-" json:"clientName"`
	ID         bson.ObjectID `bson:"_id" json:"id"`
	Name       string        `bson:"machine_name" json:"name"`
	AssetCode  string        `bson:"asset_code" json:"assetCode"`
}

type UsageEvent struct {
	ID           string        `json:"eventId"`
	Run          string        `json:"sessionId"`
	Action       string        `json:"action"`
	Machine      bson.ObjectID `json:"machineId"`
	At           time.Time     `json:"occurredAt"`
	Offline      bool          `json:"offline"`
	ExpectedUser bson.ObjectID `json:"userId"`
}

var uuidPattern = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$")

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

func (s *Store) ApplyEvent(ctx context.Context, u Identity, e UsageEvent) (schema.Session, error) {
	if u.ID != e.ExpectedUser || !hasPermission(u, OperatePermission) {
		return schema.Session{}, ErrScope
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	e.At = e.At.UTC().Truncate(time.Second)
	if !uuidPattern.MatchString(e.Run) || !uuidPattern.MatchString(e.ID) || e.At.IsZero() || e.At.After(now.Add(5*time.Second)) {
		return schema.Session{}, bad("invalid event ID or device timestamp")
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	r, err := s.run(ctx, e.Run)
	switch e.Action {
	case "start":
		if e.ID != e.Run {
			return r, bad("the start event ID must be the session ID")
		}
		if err == nil {
			if r.Operator != u.ID || r.Machine != e.Machine || !r.Start.Equal(e.At) {
				return r, ErrConflict
			}
			return r, nil
		}
		if !errors.Is(err, mongo.ErrNoDocuments) {
			return r, err
		}
		a, err := s.allocation(ctx, e.Machine, e.At)
		if err != nil {
			return r, err
		}
		if !u.allows(OperatePermission, a.Client.ID, a.Site.ID) || !a.Site.Active || !a.Client.Active {
			return r, ErrScope
		}
		r = schema.Session{ID: e.Run, Operator: u.ID, Machine: a.Machine.ID, MachineName: a.Machine.Name, Asset: a.Machine.AssetCode, Type: a.Machine.TypeID, Site: a.Site.ID, SiteName: a.Site.Name, Client: a.Client.ID, ClientName: a.Client.Name, Deployment: a.Placement.ID, Start: e.At, Received: now, Status: "running", Exclusive: true, Flags: []string{}, Audit: []schema.Audit{{Action: "start", Actor: u.ID, At: now}}, Revision: 1}
		if err = s.price(ctx, &r, e.At); err != nil {
			return r, err
		}
		conflict, err := s.overlap(ctx, r, nil, false)
		if err != nil {
			return r, err
		}
		if conflict && !e.Offline {
			return r, fmt.Errorf("%w: machine already in use", ErrConflict)
		}
		if conflict {
			r.Flags = append(r.Flags, "possible_overlap")
		}
		if now.Sub(e.At) > 5*time.Minute {
			r.Flags = append(r.Flags, "late_start")
		}
		_, err = s.db.Collection("machine_sessions").InsertOne(ctx, r)
		if mongo.IsDuplicateKeyError(err) {
			existing, loadErr := s.run(ctx, e.Run)
			if loadErr == nil && existing.Operator == u.ID && existing.Machine == r.Machine && existing.Start.Equal(r.Start) {
				return existing, nil
			}
			if !e.Offline {
				return r, fmt.Errorf("%w: operator or machine already running", ErrConflict)
			}
			r.Exclusive = false
			r.Flags = append(r.Flags, "concurrent_start")
			_, err = s.db.Collection("machine_sessions").InsertOne(ctx, r)
		}
		return r, err
	case "stop":
		if err != nil {
			return r, err
		}
		if r.Operator != u.ID || r.Machine != e.Machine {
			return r, ErrScope
		}
		if r.StopEvent == e.ID && r.DeviceStop != nil && r.DeviceStop.Equal(e.At) {
			return r, nil
		}
		if e.At.Before(r.Start) || e.ID == e.Run {
			return r, bad("invalid stop time or event ID")
		}
		if r.Stop != nil {
			for _, entry := range r.Audit {
				if entry.EventID == e.ID {
					if entry.DeviceAt == nil || !entry.DeviceAt.Equal(e.At) {
						return r, ErrConflict
					}
					return r, nil
				}
			}
			if r.StopEvent == e.ID {
				return r, ErrConflict
			}
			// A late stop is evidence. Keep the established end and its charge
			// until a supervisor reconciles the two times.
			if r.StopEvent == "" {
				r.StopEvent = e.ID
				r.DeviceStop = &e.At
				r.StopReceived = &now
			}
			r.Audit = append(r.Audit, schema.Audit{Action: "late_device_stop", Actor: u.ID, At: now, EventID: e.ID, DeviceAt: &e.At, Reason: e.At.Format(time.RFC3339)})
			if r.Status != "rejected" {
				r.Status = "review"
			}
			err = s.saveRun(ctx, &r)
			return r, err
		}
		r.StopEvent = e.ID
		r.DeviceStop = &e.At
		r.StopReceived = &now
		if now.Sub(e.At) > 5*time.Minute {
			r.Flags = append(r.Flags, "late_stop")
		}
		err = s.closeRun(ctx, &r, e.At, now, u.ID, "stop")
		return r, err
	default:
		return r, bad("unknown event action")
	}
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
