package supervisor_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/schema"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestSupervisorQueueAndApprovals(t *testing.T) {
	ctx, db := testutil.Database(t)
	s := store.New(db)
	client, site, other := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	supervisor := store.Identity{ID: bson.NewObjectID(), Grants: []store.Grant{{Permission: store.ReviewPermission, Scope: "site", Target: site}}}
	now := time.Now().UTC().Truncate(time.Second)
	amount, _ := bson.ParseDecimal128("10.05")
	insert := func(id, status string, stop, priced bool, scope bson.ObjectID, flags ...string) {
		t.Helper()
		r := schema.Session{ID: id, Machine: bson.NewObjectID(), MachineName: id, Start: now, Status: status, Flags: flags, Priced: priced, Site: scope, Client: client, Revision: 1, Currency: "INR"}
		if stop {
			r.Stop = &now
		}
		if priced {
			r.Amount = &amount
		}
		if _, err := db.Collection("machine_sessions").InsertOne(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 11; i++ {
		insert(fmt.Sprintf("normal-%02d", i), "pending", true, true, site)
	}
	insert("flagged", "pending", true, true, site, "overlap")
	insert("live-warning", "running", false, false, site, "late_start")
	insert("unpriced", "pending", true, false, site)
	insert("corrected", "review", true, true, site)
	insert("live", "running", false, false, site)
	insert("resolved", "approved", true, true, site, "overlap")
	insert("rejected", "rejected", true, true, site)
	insert("outside", "pending", true, true, other)

	queue := func(group string, page int, filter bson.ObjectID) store.QueuePage {
		t.Helper()
		p, err := s.SupervisorQueue(ctx, supervisor, store.QueueQuery{Group: group, Page: page, Site: filter})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := queue("exceptions", 1, site)
	if len(p.Rows) != 4 || p.Rows[0].ID != "corrected" || p.Counts["ready"] != 11 || p.Counts["running"] != 2 || p.Counts["reviewed"] != 2 || len(p.Sites) != 1 || len(p.Clients) != 1 {
		t.Fatalf("unexpected scoped queues: %+v", p)
	}
	if p.Rows[0].Currency != "INR" || p.Rows[0].Amount == nil || p.Rows[0].Amount.String() != "10.05" {
		t.Fatalf("priced queue row missing amount: %+v", p.Rows[0])
	}
	for _, row := range p.Rows {
		if row.ID == "unpriced" && row.Amount != nil {
			t.Fatal("unpriced row included an amount")
		}
	}
	if p := queue("running", 1, site); len(p.Rows) != 2 || p.Rows[0].ID != "live-warning" || p.FilteredCount != 2 {
		t.Fatal("flagged live session missing from Running", p)
	}
	if p := queue("ready", 1, site); len(p.Rows) != 10 || p.Rows[0].ID != "normal-11" {
		t.Fatal("first page", p)
	}
	if p := queue("ready", 2, site); len(p.Rows) != 1 || p.Rows[0].ID != "normal-01" {
		t.Fatal("second page", p)
	}
	if p := queue("ready", 1, other); len(p.Rows) != 0 || p.Counts["ready"] != 0 || p.Counts["exceptions"] != 0 {
		t.Fatal("filter escaped scope", p)
	}
	if _, err := s.SupervisorSession(ctx, supervisor, "outside"); !errors.Is(err, store.ErrRecordMissing) {
		t.Fatal("detail escaped scope", err)
	}
	totals, err := s.SupervisorTotals(ctx, supervisor, store.QueueQuery{Site: site})
	if err != nil || len(totals) != 3 || totals[1].Status != "pending" || totals[1].Amount != "120.60" {
		t.Fatal("scope or amount mismatch", totals, err)
	}
	item := func(id string, rev int64) store.ApprovalItem { return store.ApprovalItem{ID: id, Revision: rev} }
	batch := []store.ApprovalItem{item("flagged", 1), item("unpriced", 1), item("normal-02", 2), item("outside", 1), item("live", 1), item("corrected", 1), item("resolved", 1), item("normal-01", 1)}
	result, err := s.ApproveNormal(ctx, supervisor, batch)
	if err != nil || len(result) != len(batch) {
		t.Fatal(result, err)
	}
	for i, res := range result {
		if res.ID != batch[i].ID || res.Approved != (i == len(batch)-1) || (!res.Approved && res.Reason == "") {
			t.Fatalf("bad per-session result: %+v", res)
		}
	}
	row, err := s.SupervisorSession(ctx, supervisor, "normal-01")
	if err != nil || row.Status != "approved" || len(row.Audit) != 1 || row.Audit[0].Actor != supervisor.ID || row.Revision != 2 {
		t.Fatal("audit", row, err)
	}
	if p := queue("ready", 2, site); p.Counts["ready"] != 10 || len(p.Rows) != 0 {
		t.Fatal("approved last row still listed", p)
	}
	again, err := s.ApproveNormal(ctx, supervisor, []store.ApprovalItem{item("normal-01", 1)})
	if err != nil || again[0].Approved {
		t.Fatal("repeat approved", again, err)
	}
	for _, items := range [][]store.ApprovalItem{nil, make([]store.ApprovalItem, 11), {item("normal-02", 1), item("normal-02", 1)}} {
		if _, err := s.ApproveNormal(ctx, supervisor, items); !errors.Is(err, store.ErrInvalidRecord) {
			t.Fatal("accepted invalid batch", err)
		}
	}
}

func TestSupervisorQueueDateFilters(t *testing.T) {
	ctx, db := testutil.Database(t)
	s := store.New(db)
	client, site, other := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	user := store.Identity{Grants: []store.Grant{{Permission: store.ReviewPermission, Scope: "site", Target: site}}}
	from := time.Date(2026, 12, 2, 18, 30, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)
	yesterday := from.Add(-time.Hour)
	stoppedToday := from.Add(time.Hour)

	insert := func(id, status string, start time.Time, stop *time.Time, scope bson.ObjectID, flags []string, audit ...schema.Audit) {
		t.Helper()
		r := schema.Session{ID: id, Status: status, Start: start, Stop: stop, Site: scope, Client: client, Priced: stop != nil, Flags: flags, Audit: audit}
		if _, err := db.Collection("machine_sessions").InsertOne(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 11; i++ {
		insert(fmt.Sprintf("ready-%02d", i), "pending", yesterday, &from, site, nil)
		insert(fmt.Sprintf("tomorrow-%02d", i), "pending", yesterday, &to, site, nil)
	}
	insert("outside", "pending", yesterday, &from, other, nil)
	insert("approved-today", "approved", yesterday, &yesterday, site, nil,
		schema.Audit{Action: "approve", At: from}, schema.Audit{Action: "stop", At: to})
	insert("rejected-tomorrow", "rejected", yesterday, &stoppedToday, site, nil, schema.Audit{Action: "reject", At: to})
	insert("legacy-review", "approved", yesterday, &stoppedToday, site, nil)
	insert("legacy-without-stop", "rejected", from, nil, site, nil)
	insert("closed-exception", "review", yesterday, &stoppedToday, site, []string{"overlap"})
	insert("live-exception", "running", from, nil, site, []string{"late_start"})

	queue := func(group string, page int) store.QueuePage {
		t.Helper()
		result, err := s.SupervisorQueue(ctx, user, store.QueueQuery{
			Group: group, Page: page, Dates: &store.QueueDateRange{From: from, To: to},
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	ready := queue("ready", 1)
	if ready.Counts["ready"] != 22 || ready.FilteredCount != 11 || len(ready.Rows) != 10 || ready.Rows[0].ID != "ready-10" {
		t.Fatal("date range was not applied before paging", ready)
	}
	if second := queue("ready", 2); second.FilteredCount != 11 || len(second.Rows) != 1 || second.Rows[0].ID != "ready-00" {
		t.Fatal("unexpected second page", second)
	}
	reviewed := queue("reviewed", 1)
	if reviewed.Counts["reviewed"] != 4 || reviewed.FilteredCount != 3 || len(reviewed.Rows) != 3 ||
		reviewed.Rows[0].ID != "legacy-review" || reviewed.Rows[0].ReviewedAt != nil || reviewed.Rows[1].ID != "legacy-without-stop" ||
		reviewed.Rows[2].ID != "approved-today" || reviewed.Rows[2].ReviewedAt == nil || !reviewed.Rows[2].ReviewedAt.Equal(from) {
		t.Fatal("unexpected reviewed dates", reviewed)
	}
	if exceptions := queue("exceptions", 1); exceptions.FilteredCount != 2 || len(exceptions.Rows) != 2 || exceptions.Rows[0].ID != "live-exception" || exceptions.Rows[1].ID != "closed-exception" {
		t.Fatal("unexpected exception dates", exceptions)
	}
}

func TestSupervisorScopeIncludesAssignedSitesWithoutSessions(t *testing.T) {
	ctx, db := testutil.Database(t)
	s := store.New(db)
	client, other, empty := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	first, second, third := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	if _, err := db.Collection("clients").InsertMany(ctx, []schema.Client{
		{ID: client, Name: "Alpha"}, {ID: other, Name: "Beta"}, {ID: empty, Name: "Gamma"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Collection("sites").InsertMany(ctx, []schema.Site{
		{ID: first, Name: "East", ClientID: client}, {ID: second, Name: "West", ClientID: client},
		{ID: third, Name: "Other", ClientID: other},
	}); err != nil {
		t.Fatal(err)
	}
	readScope := func(grants ...store.Grant) store.SupervisorScope {
		t.Helper()
		scope, err := s.SupervisorScope(ctx, store.Identity{Grants: grants})
		if err != nil {
			t.Fatal(err)
		}
		return scope
	}
	if scope := readScope(store.Grant{Permission: store.ReviewPermission, Scope: "site", Target: second},
		store.Grant{Permission: store.OperatePermission, Scope: "company"}); len(scope.Sites) != 1 || scope.Sites[0].ID != second ||
		scope.Sites[0].ClientID != client || len(scope.Clients) != 1 || scope.Clients[0].ID != client {
		t.Fatal("unexpected site scope", scope)
	}
	if scope := readScope(store.Grant{Permission: store.ReviewPermission, Scope: "client", Target: client}); len(scope.Sites) != 2 || scope.Sites[0].ID != first || scope.Sites[1].ID != second || len(scope.Clients) != 1 || scope.Clients[0].ID != client {
		t.Fatal("unexpected client scope", scope)
	}
	if scope := readScope(store.Grant{Permission: store.ReviewPermission, Scope: "client", Target: empty}); len(scope.Sites) != 0 || len(scope.Clients) != 1 || scope.Clients[0].ID != empty {
		t.Fatal("missing assigned client with no sites", scope)
	}
	if scope := readScope(store.Grant{Permission: store.ReviewPermission, Scope: "site", Target: first},
		store.Grant{Permission: store.ReviewPermission, Scope: "client", Target: other}); len(scope.Sites) != 2 ||
		scope.Sites[0].ID != first || scope.Sites[1].ID != third || len(scope.Clients) != 2 {
		t.Fatal("unexpected scope across clients", scope)
	}
	if scope := readScope(); scope.Clients == nil || scope.Sites == nil || len(scope.Clients) != 0 || len(scope.Sites) != 0 {
		t.Fatal("expected empty lists without grants", scope)
	}
	if scope := readScope(store.Grant{Permission: store.ReviewPermission, Scope: "company"}); len(scope.Sites) != 3 || len(scope.Clients) != 3 {
		t.Fatal("unexpected company scope", scope)
	}
}
