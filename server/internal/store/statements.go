package store

import (
	"collectionmanager/internal/schema"
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"math/big"
	"time"
)

type StatementRequest struct {
	Client bson.ObjectID `json:"clientId"`
	From   time.Time     `json:"from"`
	To     time.Time     `json:"to"`
}

func (s *Store) Issue(ctx context.Context, u Identity, input StatementRequest) (schema.Statement, error) {
	s.writes.Lock()
	defer s.writes.Unlock()
	var st schema.Statement
	if input.Client.IsZero() || input.From.IsZero() || !input.To.After(input.From) {
		return st, bad("choose a client and period")
	}
	if !u.clientBilling(input.Client) {
		return st, ErrScope
	}
	st.ID = input.Client.Hex() + "/" + input.From.UTC().Format(time.RFC3339Nano) + "/" + input.To.UTC().Format(time.RFC3339Nano)
	coll := s.db.Collection("billing_statements")
	err := coll.FindOne(ctx, bson.M{"_id": st.ID}).Decode(&st)
	if err == nil {
		return s.amend(ctx, u, st)
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return st, err
	}
	f := bson.M{"client_id": input.Client, "status": "approved", "stopped_at": bson.M{"$gte": input.From, "$lt": input.To}}
	cur, err := s.db.Collection("machine_sessions").Find(ctx, f, options.Find().SetSort(bson.D{{Key: "started_at", Value: 1}}))
	if err != nil {
		return st, err
	}
	defer cur.Close(ctx)
	if err = cur.All(ctx, &st.Lines); err != nil {
		return st, err
	}
	if len(st.Lines) == 0 {
		return st, bad("no approved charges in that period")
	}
	st.Version = 1
	st.Amendments = []schema.Amendment{}
	st.From = input.From
	st.To = input.To
	st.Client = input.Client
	st.Actor = u.ID
	st.Issued = time.Now().UTC()
	st.Currency = "INR"
	total := new(big.Rat)
	for _, r := range st.Lines {
		st.SessionIDs = append(st.SessionIDs, r.ID)
		amount, ok := new(big.Rat).SetString(r.Amount.String())
		if !ok {
			return st, bad("invalid approved amount")
		}
		total.Add(total, amount)
	}
	st.Total, err = bson.ParseDecimal128(total.FloatString(2))
	if err != nil {
		return st, err
	}
	_, err = coll.InsertOne(ctx, st)
	if mongo.IsDuplicateKeyError(err) {
		// Another request may have issued this exact client and period.
		findErr := coll.FindOne(ctx, bson.M{"_id": st.ID}).Decode(&st)
		if !errors.Is(findErr, mongo.ErrNoDocuments) {
			return st, findErr
		}
	}
	return st, err
}
