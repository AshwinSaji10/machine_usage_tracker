package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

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
