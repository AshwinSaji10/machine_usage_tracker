package store

import (
	"context"
	"errors"
	"log"
	"math/big"
	"sort"
	"time"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const SupervisorPageSize = 10

type QueueQuery struct {
	Group        string
	Page         int
	Client, Site bson.ObjectID
}

type QueueOption struct {
	ID   bson.ObjectID `bson:"_id" json:"id"`
	Name string        `bson:"name" json:"name"`
}

type QueueRow struct {
	ID          string     `bson:"_id" json:"id"`
	MachineName string     `bson:"machine_name" json:"machineName"`
	Asset       string     `bson:"asset_code" json:"assetCode"`
	ClientName  string     `bson:"client_name" json:"clientName"`
	SiteName    string     `bson:"site_name" json:"siteName"`
	Start       time.Time  `bson:"started_at" json:"startedAt"`
	Stop        *time.Time `bson:"stopped_at" json:"stoppedAt,omitempty"`
	Status      string     `bson:"status" json:"status"`
	Priced      bool       `bson:"priced" json:"priced"`
	Flags       []string   `bson:"flags" json:"flags"`
	Revision    int64      `bson:"revision" json:"revision"`
	LastAction  string     `bson:"last_action" json:"lastAction,omitempty"`
}

type QueuePage struct {
	AsOf     time.Time      `json:"asOf"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Counts   map[string]int `json:"counts"`
	Clients  []QueueOption  `json:"clients"`
	Sites    []QueueOption  `json:"sites"`
	Rows     []QueueRow     `json:"rows"`
}

type FinancialTotal struct {
	Status   string `json:"status"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
}

type ApprovalItem struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

type ApprovalResult struct {
	ID       string `json:"id"`
	Approved bool   `json:"approved"`
	Reason   string `json:"reason,omitempty"`
}

func (s *Store) SupervisorQueue(ctx context.Context, u Identity, q QueueQuery) (QueuePage, error) {
	page := QueuePage{AsOf: time.Now().UTC(), Page: q.Page, PageSize: SupervisorPageSize, Counts: map[string]int{"exceptions": 0, "ready": 0, "running": 0, "reviewed": 0}}
	if _, ok := page.Counts[q.Group]; !ok || q.Page < 1 || q.Page > 2147483647 {
		return page, bad("invalid queue or page")
	}
	direction := -1
	if q.Group == "exceptions" {
		direction = 1
	}
	clientFilter := bson.M{}
	if !q.Client.IsZero() {
		clientFilter["client_id"] = q.Client
	}
	match := bson.M{"$match": q.filters()}
	//mongodb aggregation pipeline
	pipeline := bson.A{
		bson.M{"$match": u.scopeFilter(ReviewPermission)},
		bson.M{"$project": bson.M{
			"machine_name": 1, "asset_code": 1, "client_id": 1, "client_name": 1,
			"site_id": 1, "site_name": 1, "started_at": 1, "stopped_at": 1,
			"status": 1, "priced": 1, "revision": 1, "flags": 1, "queue": reviewGroup(),
			"last_action": bson.M{"$arrayElemAt": bson.A{"$audit.action", -1}},
		}},
		bson.M{"$facet": bson.M{
			"clients": queueOptions("client", bson.M{}),
			"sites":   queueOptions("site", clientFilter),
			"counts":  bson.A{match, bson.M{"$group": bson.M{"_id": "$queue", "count": bson.M{"$sum": 1}}}},
			"rows": bson.A{
				match,
				bson.M{"$match": bson.M{"queue": q.Group}},
				bson.M{"$sort": bson.D{{Key: "started_at", Value: direction}, {Key: "_id", Value: direction}}},
				bson.M{"$skip": int64(q.Page-1) * SupervisorPageSize},
				bson.M{"$limit": SupervisorPageSize},
			},
		}},
	}
	cur, err := s.db.Collection("machine_sessions").Aggregate(ctx, pipeline)
	if err != nil {
		return page, err
	}
	defer cur.Close(ctx)
	var result struct {
		Clients, Sites []QueueOption
		Counts         []struct {
			Group string `bson:"_id"`
			Count int
		}
		Rows []QueueRow
	}
	if !cur.Next(ctx) {
		return page, cur.Err()
	}
	if err := cur.Decode(&result); err != nil {
		return page, err
	}
	page.Clients, page.Sites, page.Rows = result.Clients, result.Sites, result.Rows
	for _, item := range result.Counts {
		page.Counts[item.Group] = item.Count
	}
	return page, nil
}

func (s *Store) SupervisorSession(ctx context.Context, u Identity, id string) (schema.Session, error) {
	filter := u.scopeFilter(ReviewPermission)
	filter["_id"] = id
	var row schema.Session
	err := s.db.Collection("machine_sessions").FindOne(ctx, filter).Decode(&row)
	if err == nil && row.Stop == nil {
		err = s.price(ctx, &row, time.Now())
	}
	return row, err
}

// Read only price inputs when the financial summary is requested. Live runs use
// the same as-of time and agreement pricing as the individual session detail.
func (s *Store) SupervisorTotals(ctx context.Context, u Identity, q QueueQuery) ([]FinancialTotal, error) {
	filter := q.filters()
	filter["$and"] = bson.A{u.scopeFilter(ReviewPermission)}
	filter["status"] = bson.M{"$ne": "rejected"}
	cur, err := s.db.Collection("machine_sessions").Find(ctx, filter, options.Find().SetProjection(bson.M{"client_id": 1, "machine_type_id": 1, "started_at": 1, "stopped_at": 1, "status": 1, "priced": 1, "currency": 1, "amount": 1}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	totals := map[[2]string]*big.Rat{}
	now := time.Now().UTC()
	for cur.Next(ctx) {
		var r schema.Session
		if err := cur.Decode(&r); err != nil {
			return nil, err
		}
		if r.Stop == nil {
			if err := s.price(ctx, &r, now); err != nil {
				return nil, err
			}
		}
		if !r.Priced || r.Amount == nil {
			continue
		}
		amount, ok := new(big.Rat).SetString(r.Amount.String())
		if !ok {
			return nil, errors.New("invalid stored session amount")
		}
		key := [2]string{r.Status, r.Currency}
		if totals[key] == nil {
			totals[key] = new(big.Rat)
		}
		totals[key].Add(totals[key], amount)
	}
	out := make([]FinancialTotal, 0, len(totals))
	for key, amount := range totals {
		out = append(out, FinancialTotal{key[0], key[1], amount.FloatString(2)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Status == out[j].Status {
			return out[i].Currency < out[j].Currency
		}
		return out[i].Status < out[j].Status
	})
	return out, cur.Err()
}

func (s *Store) ApproveNormal(ctx context.Context, u Identity, items []ApprovalItem) ([]ApprovalResult, error) {
	if len(items) < 1 || len(items) > SupervisorPageSize {
		return nil, bad("select between 1 and 10 sessions")
	}
	seen := map[string]bool{}
	for _, item := range items {
		if item.ID == "" || item.Revision < 1 || seen[item.ID] {
			return nil, bad("each selected session needs a unique ID and a revision")
		}
		seen[item.ID] = true
	}
	out := make([]ApprovalResult, 0, len(items))
	for _, item := range items {
		_, err := s.review(ctx, u, item.ID, Decision{Action: "approve", Revision: item.Revision}, true, ReviewPermission)
		result := ApprovalResult{ID: item.ID, Approved: err == nil}
		switch {
		case err == nil:
		case errors.Is(err, ErrScope), errors.Is(err, ErrRecordMissing):
			result.Reason = "Session unavailable in your scope."
		case err == ErrConflict:
			result.Reason = "Session changed. Review the latest version."
		case errors.Is(err, ErrInvalidRecord), errors.Is(err, ErrConflict):
			result.Reason = err.Error()
		default:
			log.Print(err)
			result.Reason = "Could not verify approval. Refresh the queue to check its status."
		}
		out = append(out, result)
	}
	return out, nil
}

func (s *Store) Review(ctx context.Context, u Identity, id string, d Decision) (schema.Session, error) {
	return s.review(ctx, u, id, d, false, ReviewPermission)
}

func (q QueueQuery) filters() bson.M {
	f := bson.M{}
	if !q.Client.IsZero() {
		f["client_id"] = q.Client
	}
	if !q.Site.IsZero() {
		f["site_id"] = q.Site
	}
	return f
}

// Classify resolved sessions first: their historical flags remain on the record.
func reviewGroup() bson.M {
	closed := bson.M{"$ne": bson.A{bson.M{"$ifNull": bson.A{"$stopped_at", nil}}, nil}}
	clean := bson.M{"$eq": bson.A{bson.M{"$size": bson.M{"$ifNull": bson.A{"$flags", bson.A{}}}}, 0}}
	return bson.M{"$switch": bson.M{"branches": bson.A{
		bson.M{"case": bson.M{"$in": bson.A{"$status", bson.A{"approved", "rejected"}}}, "then": "reviewed"},
		bson.M{"case": bson.M{"$and": bson.A{closed, clean, "$priced", bson.M{"$eq": bson.A{"$status", "pending"}}}}, "then": "ready"},
		bson.M{"case": bson.M{"$and": bson.A{bson.M{"$not": bson.A{closed}}, clean, bson.M{"$eq": bson.A{"$status", "running"}}}}, "then": "running"},
	}, "default": "exceptions"}}
}

func queueOptions(field string, match bson.M) bson.A {
	return bson.A{
		bson.M{"$match": match},
		bson.M{"$group": bson.M{"_id": "$" + field + "_id", "name": bson.M{"$max": "$" + field + "_name"}}},
		bson.M{"$sort": bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}},
	}
}
