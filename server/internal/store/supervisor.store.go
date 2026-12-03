package store

import (
	"context"
	"errors"
	"log"
	"math/big"
	"slices"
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
	Dates        *QueueDateRange
}

type QueueDateRange struct{ From, To time.Time }

type QueueOption struct {
	ID   bson.ObjectID `bson:"_id" json:"id"`
	Name string        `bson:"name" json:"name"`
}

type SupervisorSite struct {
	QueueOption `bson:",inline"`
	ClientID    bson.ObjectID `bson:"client_id" json:"clientId"`
}

type SupervisorScope struct {
	Clients []QueueOption    `json:"clients"`
	Sites   []SupervisorSite `json:"sites"`
}

type QueueRow struct {
	ID          string           `bson:"_id" json:"id"`
	MachineName string           `bson:"machine_name" json:"machineName"`
	Asset       string           `bson:"asset_code" json:"assetCode"`
	ClientName  string           `bson:"client_name" json:"clientName"`
	SiteName    string           `bson:"site_name" json:"siteName"`
	Start       time.Time        `bson:"started_at" json:"startedAt"`
	Stop        *time.Time       `bson:"stopped_at" json:"stoppedAt,omitempty"`
	ReviewedAt  *time.Time       `bson:"reviewed_at" json:"reviewedAt,omitempty"`
	Status      string           `bson:"status" json:"status"`
	Priced      bool             `bson:"priced" json:"priced"`
	Currency    string           `bson:"currency" json:"currency"`
	Amount      *bson.Decimal128 `bson:"amount,omitempty" json:"amount,omitempty"`
	Flags       []string         `bson:"flags" json:"flags"`
	Revision    int64            `bson:"revision" json:"revision"`
	LastAction  string           `bson:"last_action" json:"lastAction,omitempty"`
}

type QueuePage struct {
	AsOf          time.Time      `json:"asOf"`
	Page          int            `json:"page"`
	PageSize      int            `json:"pageSize"`
	Counts        map[string]int `json:"counts"`
	FilteredCount int            `json:"filteredCount"`
	Clients       []QueueOption  `json:"clients"`
	Sites         []QueueOption  `json:"sites"`
	Rows          []QueueRow     `json:"rows"`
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

func (s *Store) SupervisorScope(ctx context.Context, u Identity) (SupervisorScope, error) {
	scope := SupervisorScope{Clients: []QueueOption{}, Sites: []SupervisorSite{}}
	clientIDs, siteIDs, company := u.scopeTargets(ReviewPermission)
	siteFilter := bson.M{}
	if !company {
		siteFilter["$or"] = bson.A{bson.M{"_id": bson.M{"$in": siteIDs}}, bson.M{"client_id": bson.M{"$in": clientIDs}}}
	}
	sites, err := s.db.Collection("sites").Find(ctx, siteFilter, options.Find().
		SetProjection(bson.M{"name": 1, "client_id": 1}).SetSort(bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return scope, err
	}
	if err = sites.All(ctx, &scope.Sites); err != nil {
		return scope, err
	}
	clientFilter := bson.M{}
	if !company {
		for _, site := range scope.Sites {
			clientIDs = append(clientIDs, site.ClientID)
		}
		clientFilter["_id"] = bson.M{"$in": clientIDs}
	}
	clients, err := s.db.Collection("clients").Find(ctx, clientFilter, options.Find().
		SetProjection(bson.M{"name": 1}).SetSort(bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return scope, err
	}
	err = clients.All(ctx, &scope.Clients)
	return scope, err
}

func (s *Store) SupervisorQueue(ctx context.Context, u Identity, q QueueQuery) (QueuePage, error) {
	page := QueuePage{AsOf: time.Now().UTC(), Page: q.Page, PageSize: SupervisorPageSize, Counts: map[string]int{"exceptions": 0, "ready": 0, "running": 0, "reviewed": 0}}
	if _, ok := page.Counts[q.Group]; !ok || q.Page < 1 || q.Page > 2147483647 {
		return page, bad("invalid queue or page")
	}
	if q.Dates != nil && (q.Group == "running" || !q.Dates.From.Before(q.Dates.To)) {
		return page, bad("invalid queue date range")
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
	closed := bson.M{"$ne": bson.A{bson.M{"$ifNull": bson.A{"$stopped_at", nil}}, nil}}
	running := bson.M{"$and": bson.A{bson.M{"$not": bson.A{closed}}, bson.M{"$eq": bson.A{"$status", "running"}}}}
	projection := bson.M{
		"machine_name": 1, "asset_code": 1, "client_id": 1, "client_name": 1,
		"site_id": 1, "site_name": 1, "started_at": 1, "stopped_at": 1,
		"status": 1, "priced": 1, "currency": 1, "amount": 1, "revision": 1, "flags": 1, "queue": reviewGroup(closed, running),
		"running": running, "last_action": bson.M{"$arrayElemAt": bson.A{"$audit.action", -1}},
	}
	selection := q.filters()
	var queueDate any = bson.M{"$ifNull": bson.A{"$stopped_at", "$started_at"}}
	if q.Group == "running" {
		selection["running"] = true
		queueDate = "$started_at"
	} else {
		selection["queue"] = q.Group
	}
	if q.Group == "reviewed" {
		projection["reviewed_at"] = latestReviewDate()
		queueDate = bson.M{"$ifNull": bson.A{"$reviewed_at", queueDate}}
	}
	rows := bson.A{bson.M{"$match": selection}, bson.M{"$set": bson.M{"queue_date": queueDate}}}
	facets := bson.M{
		"clients": queueOptions("client", bson.M{}),
		"sites":   queueOptions("site", clientFilter),
		"counts": bson.A{match, bson.M{"$group": bson.M{
			"_id": "$queue", "count": bson.M{"$sum": 1}, "running": bson.M{"$sum": bson.M{"$cond": bson.A{"$running", 1, 0}}},
		}}},
	}
	if q.Dates != nil {
		rows = append(rows, bson.M{"$match": bson.M{"queue_date": bson.M{"$gte": q.Dates.From, "$lt": q.Dates.To}}})
		facets["filtered"] = slices.Concat(rows, bson.A{bson.M{"$count": "count"}})
	}
	facets["rows"] = append(rows,
		bson.M{"$sort": bson.D{{Key: "queue_date", Value: direction}, {Key: "_id", Value: direction}}},
		bson.M{"$skip": int64(q.Page-1) * SupervisorPageSize},
		bson.M{"$limit": SupervisorPageSize},
	)
	pipeline := bson.A{
		bson.M{"$match": u.scopeFilter(ReviewPermission)},
		bson.M{"$project": projection},
		bson.M{"$facet": facets},
	}
	cur, err := s.db.Collection("machine_sessions").Aggregate(ctx, pipeline)
	if err != nil {
		return page, err
	}
	defer cur.Close(ctx)
	var result struct {
		Clients, Sites []QueueOption
		Counts         []struct {
			Group   string `bson:"_id"`
			Count   int
			Running int
		}
		Filtered []struct{ Count int }
		Rows     []QueueRow
	}
	if !cur.Next(ctx) {
		return page, cur.Err()
	}
	if err := cur.Decode(&result); err != nil {
		return page, err
	}
	page.Clients, page.Sites, page.Rows = result.Clients, result.Sites, result.Rows
	liveCount := 0
	for _, item := range result.Counts {
		page.Counts[item.Group] = item.Count
		liveCount += item.Running
	}
	page.Counts["running"] = liveCount
	if q.Dates == nil {
		page.FilteredCount = page.Counts[q.Group]
	} else if len(result.Filtered) != 0 {
		page.FilteredCount = result.Filtered[0].Count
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

// Classify resolved sessions first because their historical flags remain on the record.
// Flagged live sessions belong to Exceptions and are also selected by the running filter.
func reviewGroup(closed, running bson.M) bson.M {
	clean := bson.M{"$eq": bson.A{bson.M{"$size": bson.M{"$ifNull": bson.A{"$flags", bson.A{}}}}, 0}}
	return bson.M{"$switch": bson.M{"branches": bson.A{
		bson.M{"case": bson.M{"$in": bson.A{"$status", bson.A{"approved", "rejected"}}}, "then": "reviewed"},
		bson.M{"case": bson.M{"$and": bson.A{closed, clean, "$priced", bson.M{"$eq": bson.A{"$status", "pending"}}}}, "then": "ready"},
		bson.M{"case": bson.M{"$and": bson.A{running, clean}}, "then": "running"},
	}, "default": "exceptions"}}
}

func latestReviewDate() bson.M {
	return bson.M{"$max": bson.M{"$map": bson.M{
		"input": bson.M{"$ifNull": bson.A{"$audit", bson.A{}}},
		"as":    "entry",
		"in": bson.M{"$cond": bson.A{
			bson.M{"$in": bson.A{"$$entry.action", bson.A{"approve", "reject"}}}, "$$entry.at", nil,
		}},
	}}}
}

func queueOptions(field string, match bson.M) bson.A {
	return bson.A{
		bson.M{"$match": match},
		bson.M{"$group": bson.M{"_id": "$" + field + "_id", "name": bson.M{"$max": "$" + field + "_name"}}},
		bson.M{"$sort": bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}},
	}
}
