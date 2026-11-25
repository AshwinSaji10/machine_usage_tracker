package store

import (
	"context"
	"math/big"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Preserve the issued document's original lines. Each later issue records only
// the difference for newly approved or corrected work, including credits.
func (s *Store) amend(ctx context.Context, u Identity, st schema.Statement) (schema.Statement, error) {
	previous := map[string]schema.Session{}
	for _, r := range st.Lines {
		previous[r.ID] = r
	}
	balance := st.Total
	for _, am := range st.Amendments {
		for _, line := range am.Lines {
			previous[line.Run.ID] = line.Run
		}
		balance = am.Total
	}
	total, ok := new(big.Rat).SetString(balance.String())
	if !ok {
		return st, bad("invalid statement balance")
	}
	filter := bson.M{"client_id": st.Client, "$or": bson.A{
		bson.M{"_id": bson.M{"$in": st.SessionIDs}, "status": bson.M{"$in": bson.A{"approved", "rejected"}}},
		bson.M{"stopped_at": bson.M{"$gte": st.From, "$lt": st.To}, "status": "approved"},
	}}
	cur, err := s.db.Collection("machine_sessions").Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "started_at", Value: 1}}))
	if err != nil {
		return st, err
	}
	defer cur.Close(ctx)
	am := schema.Amendment{At: time.Now().UTC(), By: u.ID}
	newIDs := []string{}
	for cur.Next(ctx) {
		var r schema.Session
		if err = cur.Decode(&r); err != nil {
			return st, err
		}
		old, seen := previous[r.ID]
		if seen && old.Revision == r.Revision {
			continue
		}
		delta := new(big.Rat)
		if r.Status == "approved" {
			if _, ok := delta.SetString(r.Amount.String()); !ok {
				return st, bad("invalid approved charge")
			}
		}
		if seen && old.Status == "approved" {
			prev, ok := new(big.Rat).SetString(old.Amount.String())
			if !ok {
				return st, bad("invalid original charge")
			}
			delta.Sub(delta, prev)
		}
		if !seen {
			newIDs = append(newIDs, r.ID)
		}
		exact, err := bson.ParseDecimal128(delta.FloatString(2))
		if err != nil {
			return st, err
		}
		var seconds int64
		if r.Status == "approved" {
			seconds = int64(r.Stop.Sub(r.Start) / time.Second)
		}
		if seen && old.Status == "approved" {
			seconds -= int64(old.Stop.Sub(old.Start) / time.Second)
		}
		am.Lines = append(am.Lines, schema.AdjustmentLine{Run: r, Delta: exact, Seconds: seconds})
		total.Add(total, delta)
	}
	if err = cur.Err(); err != nil {
		return st, err
	}
	if len(am.Lines) == 0 {
		return st, nil
	}
	am.Total, err = bson.ParseDecimal128(total.FloatString(2))
	if err != nil {
		return st, err
	}
	update := bson.M{"$push": bson.M{"amendments": am}, "$inc": bson.M{"version": 1}}
	if len(newIDs) > 0 {
		update["$addToSet"] = bson.M{"session_ids": bson.M{"$each": newIDs}}
	}
	res, err := s.db.Collection("billing_statements").UpdateOne(ctx, bson.M{"_id": st.ID, "version": st.Version}, update)
	if mongo.IsDuplicateKeyError(err) {
		return st, ErrConflict
	}
	if err != nil {
		return st, err
	}
	if res.MatchedCount != 1 {
		return st, ErrConflict
	}
	st.Version++
	st.Amendments = append(st.Amendments, am)
	st.SessionIDs = append(st.SessionIDs, newIDs...)
	return st, nil
}
