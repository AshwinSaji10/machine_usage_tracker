package store

import (
	"collectionmanager/internal/schema"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

const EscalatedFlag = "escalated"

type Decision struct {
	Action   string     `json:"action"`
	Reason   string     `json:"reason"`
	Stop     *time.Time `json:"stoppedAt"`
	Revision int64      `json:"revision"`
}

func (s *Store) Review(ctx context.Context, u Identity, id string, d Decision) (schema.Session, error) {
	return s.review(ctx, u, id, d, false, ReviewPermission)
}

// BillingResolve applies approve/reject/correct on sessions escalated to billing.
func (s *Store) BillingResolve(ctx context.Context, u Identity, id string, d Decision) (schema.Session, error) {
	if d.Action == "escalate" {
		return schema.Session{}, bad("billing cannot escalate sessions")
	}
	return s.review(ctx, u, id, d, false, BillingPermission)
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
