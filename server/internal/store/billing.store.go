package store

import (
	"context"
	"errors"
	"math/big"
	"time"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type BillingMachine struct {
	MachineOption
	WarehouseName string `json:"warehouseName,omitempty"`
}

type BillingClient struct {
	ID   bson.ObjectID `bson:"_id" json:"id"`
	Name string        `bson:"name" json:"name"`
}

type BillingCatalog struct {
	Machines []BillingMachine `json:"machines"`
	Clients  []BillingClient  `json:"clients"`
}

type StatementRequest struct {
	Client bson.ObjectID `json:"clientId"`
	From   time.Time     `json:"from"`
	To     time.Time     `json:"to"`
}

func (s *Store) BillingCatalog(ctx context.Context, u Identity) (BillingCatalog, error) {
	out := BillingCatalog{Machines: []BillingMachine{}, Clients: []BillingClient{}}
	if !hasPermission(u, BillingPermission) {
		return out, ErrScope
	}
	clients, err := s.db.Collection("clients").Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return out, err
	}
	defer clients.Close(ctx)
	clientNames := map[bson.ObjectID]string{}
	for clients.Next(ctx) {
		var client BillingClient
		if err := clients.Decode(&client); err != nil {
			return out, err
		}
		clientNames[client.ID] = client.Name
		if u.clientBilling(client.ID) {
			out.Clients = append(out.Clients, client)
		}
	}
	if err := clients.Err(); err != nil {
		return out, err
	}

	machines, err := s.db.Collection("machines").Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "asset_code", Value: 1}}))
	if err != nil {
		return out, err
	}
	defer machines.Close(ctx)
	now := time.Now().UTC()
	companyWide := u.allows(BillingPermission, bson.NilObjectID, bson.NilObjectID)
	for machines.Next(ctx) {
		var row BillingMachine
		if err := machines.Decode(&row.MachineOption); err != nil {
			return out, err
		}
		placement, err := s.currentPlacement(ctx, row.ID, now)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return out, err
		}
		if !placement.Site.IsZero() {
			var site schema.Site
			if err := s.db.Collection("sites").FindOne(ctx, bson.M{"_id": placement.Site}).Decode(&site); err != nil {
				return out, err
			}
			if !u.allows(BillingPermission, site.ClientID, site.ID) {
				continue
			}
			row.SiteName, row.ClientName = site.Name, clientNames[site.ClientID]
		} else {
			if !companyWide {
				continue
			}
			if !placement.Warehouse.IsZero() {
				var warehouse schema.Warehouse
				if err := s.db.Collection("warehouses").FindOne(ctx, bson.M{"_id": placement.Warehouse}).Decode(&warehouse); err != nil {
					return out, err
				}
				row.WarehouseName = warehouse.Name
			}
		}
		out.Machines = append(out.Machines, row)
	}
	return out, machines.Err()
}

// BillingEscalations returns open sessions escalated to billing for resolution.
func (s *Store) BillingEscalations(ctx context.Context, u Identity) ([]schema.Session, error) {
	filter := u.scopeFilter(BillingPermission)
	filter["flags"] = EscalatedFlag
	filter["status"] = bson.M{"$nin": bson.A{"approved", "rejected"}}
	cur, err := s.db.Collection("machine_sessions").Find(
		ctx,
		filter,
		options.Find().SetSort(bson.D{{Key: "started_at", Value: 1}, {Key: "_id", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var rows []schema.Session
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []schema.Session{}
	}
	return rows, nil
}

func (s *Store) BillingSession(ctx context.Context, u Identity, id string) (schema.Session, error) {
	filter := u.scopeFilter(BillingPermission)
	filter["_id"] = id
	var row schema.Session
	err := s.db.Collection("machine_sessions").FindOne(ctx, filter).Decode(&row)
	if err == nil && row.Stop == nil {
		err = s.price(ctx, &row, time.Now())
	}
	return row, err
}

// BillingResolve applies approve/reject/correct on sessions escalated to billing.
func (s *Store) BillingResolve(ctx context.Context, u Identity, id string, d Decision) (schema.Session, error) {
	if d.Action == "escalate" {
		return schema.Session{}, bad("billing cannot escalate sessions")
	}
	return s.review(ctx, u, id, d, false, BillingPermission)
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
