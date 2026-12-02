package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"collectionmanager/internal/pricing"
	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const EscalatedFlag = "escalated"

type Decision struct {
	Action   string     `json:"action"`
	Reason   string     `json:"reason"`
	Stop     *time.Time `json:"stoppedAt"`
	Revision int64      `json:"revision"`
}

func (s *Store) Sessions(ctx context.Context, u Identity, permission string) ([]schema.Session, error) {
	filter := u.scopeFilter(permission)
	if permission == OperatePermission {
		filter = bson.M{"operator_id": u.ID, "$or": bson.A{bson.M{"stopped_at": bson.M{"$exists": false}}, bson.M{"stopped_at": bson.M{"$gte": time.Now().Add(-48 * time.Hour)}}}}
	}
	cur, err := s.db.Collection("machine_sessions").Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "started_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	rows := []schema.Session{}
	for cur.Next(ctx) {
		var r schema.Session
		if err = cur.Decode(&r); err != nil {
			return nil, err
		}
		if r.Stop == nil && permission != OperatePermission {
			if err = s.price(ctx, &r, time.Now()); err != nil {
				return nil, err
			}
		}
		rows = append(rows, r)
	}
	return rows, cur.Err()
}

func (s *Store) AutoClose(ctx context.Context) error {
	cur, err := s.db.Collection("machine_sessions").Find(ctx, bson.M{"status": "running"})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var r schema.Session
		if err := cur.Decode(&r); err != nil {
			return err
		}
		var t schema.MachineType
		if err := s.db.Collection("machine_types").FindOne(ctx, bson.M{"_id": r.Type}).Decode(&t); err != nil {
			return err
		}
		if t.MaxRunMinutes <= 0 {
			continue
		}
		end := r.Start.Add(time.Duration(t.MaxRunMinutes) * time.Minute)
		now := time.Now().UTC()
		if end.After(now) {
			continue
		}
		r.Flags = append(r.Flags, "missing_stop")
		err = s.closeRun(ctx, &r, end, now, bson.NilObjectID, "auto_stop")
		if err != nil && !errors.Is(err, ErrConflict) {
			return err
		}
	}
	return cur.Err()
}

func (s *Store) run(ctx context.Context, id string) (schema.Session, error) {
	var r schema.Session
	err := s.db.Collection("machine_sessions").FindOne(ctx, bson.M{"_id": id}).Decode(&r)
	return r, err
}

func (s *Store) overlap(ctx context.Context, r schema.Session, end *time.Time, approvedOnly bool) (bool, error) {
	f := bson.M{"_id": bson.M{"$ne": r.ID}, "machine_id": r.Machine, "$or": bson.A{bson.M{"stopped_at": bson.M{"$exists": false}}, bson.M{"stopped_at": bson.M{"$gt": r.Start}}}, "status": bson.M{"$ne": "rejected"}}
	if end != nil {
		f["started_at"] = bson.M{"$lt": *end}
	}
	if approvedOnly {
		f["status"] = "approved"
	}
	err := s.db.Collection("machine_sessions").FindOne(ctx, f, options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) closeRun(ctx context.Context, r *schema.Session, end, received time.Time, actor bson.ObjectID, action string) error {
	var typ schema.MachineType
	if err := s.db.Collection("machine_types").FindOne(ctx, bson.M{"_id": r.Type}).Decode(&typ); err != nil {
		return err
	}
	if typ.MaxRunMinutes > 0 && end.Sub(r.Start) > time.Duration(typ.MaxRunMinutes)*time.Minute {
		r.Flags = append(r.Flags, "excess_duration")
	}
	r.Stop = &end
	r.Exclusive = false
	r.Status = "pending"
	overlap, err := s.overlap(ctx, *r, &end, false)
	if err != nil {
		return err
	}
	if overlap {
		r.Flags = append(r.Flags, "overlap")
	}
	// A transfer while the timer was running needs review even if the old site still exists.
	if end.After(r.Start) {
		a, err := s.allocation(ctx, r.Machine, end.Add(-time.Nanosecond))
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return err
		}
		if err != nil || a.Placement.ID != r.Deployment {
			r.Flags = append(r.Flags, "deployment_changed")
		}
	}
	if err := s.price(ctx, r, end); err != nil {
		return err
	}
	if !r.Priced || len(r.Flags) > 0 {
		r.Status = "review"
	}
	r.Audit = append(r.Audit, schema.Audit{Action: action, Actor: actor, At: received})
	return s.saveRun(ctx, r)
}

func (s *Store) saveRun(ctx context.Context, r *schema.Session) error {
	revision := r.Revision
	r.Revision++
	res, err := s.db.Collection("machine_sessions").ReplaceOne(ctx, bson.M{"_id": r.ID, "revision": revision}, r)
	if mongo.IsDuplicateKeyError(err) {
		return ErrConflict
	}
	if err == nil && res.MatchedCount != 1 {
		return ErrConflict
	}
	return err
}

func (s *Store) review(ctx context.Context, u Identity, id string, d Decision, normalOnly bool, permission string) (schema.Session, error) {
	s.writes.Lock()
	defer s.writes.Unlock()
	r, err := s.run(ctx, id)
	if err != nil {
		return r, err
	}
	if !u.allows(permission, r.Client, r.Site) {
		return r, ErrScope
	}
	if permission == BillingPermission && !slices.Contains(r.Flags, EscalatedFlag) {
		return r, bad("session is not escalated to billing")
	}
	if r.Revision != d.Revision || r.Stop == nil || (r.Status == "approved" && d.Action != "correct") || r.Status == "rejected" {
		return r, ErrConflict
	}
	if normalOnly && (r.Status != "pending" || !r.Priced || len(r.Flags) != 0) {
		return r, bad("session requires individual review")
	}
	now := time.Now().UTC()
	if (r.Status == "review" || d.Action != "approve") && strings.TrimSpace(d.Reason) == "" {
		return r, bad("enter a review reason")
	}
	audit := schema.Audit{Action: d.Action, Reason: d.Reason, Actor: u.ID, At: now}
	switch d.Action {
	case "correct":
		if d.Stop == nil || d.Stop.Before(r.Start) || d.Stop.After(now) {
			return r, bad("provide a valid corrected stop time")
		}
		audit.PreviousStop = r.Stop
		end := d.Stop.UTC().Truncate(time.Second)
		r.Stop = &end
		if err = s.price(ctx, &r, end); err != nil {
			return r, err
		}
		r.Status = "review"
	case "reject":
		r.Status = "rejected"
		r.Flags = withoutFlag(r.Flags, EscalatedFlag)
	case "approve":
		if !r.Priced {
			if err = s.price(ctx, &r, *r.Stop); err != nil {
				return r, err
			}
		}
		if !r.Priced {
			return r, bad("enter an agreement covering the complete run before approval")
		}
		if r.Stop.After(r.Start) {
			a, err := s.allocation(ctx, r.Machine, r.Stop.Add(-time.Nanosecond))
			if err != nil || a.Placement.ID != r.Deployment {
				return r, bad("correct the run to the deployment period before approval")
			}
		}
		conflict, err := s.overlap(ctx, r, r.Stop, true)
		if err != nil {
			return r, err
		}
		if conflict {
			return r, fmt.Errorf("%w: overlaps approved machine hours", ErrConflict)
		}
		r.Status = "approved"
		r.Flags = withoutFlag(r.Flags, EscalatedFlag)
	case "escalate":
		if permission != ReviewPermission {
			return r, bad("only supervisors can escalate sessions")
		}
		if slices.Contains(r.Flags, EscalatedFlag) {
			return r, bad("session is already escalated to billing")
		}
		r.Status = "review"
		r.Flags = append(r.Flags, EscalatedFlag)
	default:
		return r, bad("unsupported review action")
	}
	r.Audit = append(r.Audit, audit)
	err = s.saveRun(ctx, &r)
	return r, err
}

func withoutFlag(flags []string, flag string) []string {
	out := flags[:0]
	for _, item := range flags {
		if item != flag {
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		// MongoDB requires flags to be an array, including when it is empty.
		return []string{}
	}
	return slices.Clip(out)
}

func (s *Store) price(ctx context.Context, run *schema.Session, end time.Time) error {
	var card schema.RateCard
	err := s.db.Collection("client_machine_rates").FindOne(ctx, bson.M{"client_id": run.Client, "machine_type_id": run.Type}).Decode(&card)
	if errors.Is(err, mongo.ErrNoDocuments) {
		card.Currency = "INR"
	} else if err != nil {
		return err
	}
	return pricing.Apply(run, end, card)
}
