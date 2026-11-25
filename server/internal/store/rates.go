package store

import (
	"context"
	"strings"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const ManagePermission = "machine.catalog.manage"

type RateChange struct {
	Client    bson.ObjectID `json:"clientId"`
	Type      bson.ObjectID `json:"machineTypeId"`
	From      time.Time     `json:"from"`
	Until     *time.Time    `json:"until"`
	Hourly    string        `json:"hourly"`
	Agreement string        `json:"agreement"`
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
