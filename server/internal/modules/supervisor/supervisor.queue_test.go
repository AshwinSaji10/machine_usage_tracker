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
	if len(p.Rows) != 4 || p.Rows[0].ID != "corrected" || p.Counts["ready"] != 11 || p.Counts["running"] != 1 || p.Counts["reviewed"] != 2 || len(p.Sites) != 1 || len(p.Clients) != 1 {
		t.Fatalf("unexpected scoped queues: %+v", p)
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
