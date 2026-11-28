package operator_test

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

func TestHospitalTracking(t *testing.T) {
	ctx, db := testutil.Database(t)
	s := store.New(db)
	if err := s.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	admin := store.Identity{ID: bson.NewObjectID()}
	for _, p := range []string{store.ManagePermission, store.BillingPermission, store.ServicePermission} {
		admin.Grants = append(admin.Grants, store.Grant{Permission: p, Scope: "company"})
	}
	master := func(kind string, in store.MasterInput) bson.ObjectID {
		t.Helper()
		id, err := s.CreateMaster(ctx, admin, kind, in)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	client := master("clients", store.MasterInput{Code: "XYZ", Name: "Hospital XYZ"})
	other := master("clients", store.MasterInput{Code: "NEW", Name: "Hospital 2"})
	site := func(client bson.ObjectID, code string) bson.ObjectID {
		return master("sites", store.MasterInput{Client: client, Code: code, Name: "Site " + code, Timezone: "Asia/Kolkata"})
	}
	a := site(client, "A")
	b := site(client, "B")
	otherA := site(other, "A")
	if _, err := s.CreateMaster(ctx, admin, "sites", store.MasterInput{Client: client, Code: "A", Name: "Duplicate", Timezone: "Asia/Kolkata"}); !errors.Is(err, store.ErrConflict) {
		t.Fatal("duplicate site code accepted", err)
	}
	typ := master("machine_types", store.MasterInput{Name: "Scrubber", MaxMinutes: 120, ServiceHours: 2})
	machine := master("machines", store.MasterInput{Name: "Scrubber #1", Code: "QR-1", Type: typ, PurchaseDate: "2026-11-01"})
	now := time.Now().UTC().Truncate(time.Second)
	start := now.Add(-3 * time.Hour)
	rate := func(client bson.ObjectID, from time.Time, value string) error {
		return s.AddRate(ctx, admin, store.RateChange{Client: client, Type: typ, From: from, Hourly: value, Agreement: "signed agreement"})
	}
	if err := rate(client, start, "600"); err != nil {
		t.Fatal(err)
	}
	if err := rate(client, start, "900"); !errors.Is(err, store.ErrConflict) {
		t.Fatal("overlapping version accepted", err)
	}
	transfer := func(site bson.ObjectID, at time.Time) {
		t.Helper()
		if err := s.Transfer(ctx, admin, store.Transfer{Machine: machine, Site: site, From: at, Custody: "S&C site team"}); err != nil {
			t.Fatal(err)
		}
	}
	transfer(a, start)
	operator := store.Identity{ID: bson.NewObjectID(), Permissions: []string{store.OperatePermission}, Grants: []store.Grant{{Permission: store.OperatePermission, Scope: "site", Target: a}}}
	supervisor := store.Identity{ID: bson.NewObjectID(), Grants: []store.Grant{{Permission: store.ReviewPermission, Scope: "site", Target: a}}}
	runID := "11111111-1111-4111-8111-111111111111"
	event := store.UsageEvent{ID: runID, Run: runID, Action: "start", At: start, ExpectedUser: operator.ID, Machine: machine, Offline: true}
	apply := func(e store.UsageEvent) schema.Session {
		t.Helper()
		r, err := s.ApplyEvent(ctx, operator, e)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := apply(event)
	apply(event)
	if r.Site != a || r.Client != client || !r.Priced {
		t.Fatal("incorrect session allocation", r)
	}
	list, err := s.Sessions(ctx, supervisor, store.ReviewPermission)
	if err != nil || len(list) != 1 || list[0].Amount == nil {
		t.Fatal("missing live charge", err)
	}
	wrong := supervisor
	wrong.Grants = []store.Grant{{Permission: store.ReviewPermission, Scope: "site", Target: b}}
	list, err = s.Sessions(ctx, wrong, store.ReviewPermission)
	if err != nil || len(list) != 0 {
		t.Fatal("site isolation failed", err)
	}
	stop := event
	stop.ID = "22222222-2222-4222-8222-222222222222"
	stop.Action = "stop"
	stop.At = start.Add(35 * time.Minute)
	r = apply(stop)
	replay := apply(stop)
	if r.Amount == nil || r.Amount.String() != "350.00" || r.Revision != replay.Revision {
		t.Fatal("charge or replay", r)
	}
	period := store.StatementRequest{Client: client, From: start, To: stop.At.Add(time.Hour)}
	if _, err := s.Issue(ctx, admin, period); err == nil {
		t.Fatal("pending run billed")
	}
	decide := store.Decision{Action: "approve", Reason: "Verified offline times", Revision: r.Revision}
	if _, err := s.Review(ctx, wrong, r.ID, decide); !errors.Is(err, store.ErrScope) {
		t.Fatal("approved out of scope")
	}
	r, err = s.Review(ctx, supervisor, r.ID, decide)
	if err != nil || r.Status != "approved" {
		t.Fatal(err)
	}
	issued, err := s.Issue(ctx, admin, period)
	if err != nil || issued.Total.String() != "350.00" {
		t.Fatal(issued, err)
	}
	transfer(otherA, stop.At.Add(time.Minute))
	if rows, err := s.Machines(ctx, operator); err != nil || len(rows) != 0 {
		t.Fatal("transferred asset still available", err)
	}
	historical, err := s.Issue(ctx, admin, period)
	if err != nil || historical.Lines[0].Site != a || historical.Total.String() != "350.00" {
		t.Fatal("historical statement changed", err)
	}
	operator.Grants = append(operator.Grants, store.Grant{Permission: store.OperatePermission, Scope: "client", Target: other})
	start2 := stop.At.Add(5 * time.Minute)
	event.ID = "33333333-3333-4333-8333-333333333333"
	event.Run = event.ID
	event.At = start2
	second := apply(event)
	if second.Priced || second.Client != other {
		t.Fatal("missing rate assigned a price")
	}
	if err := rate(other, start2, "800"); err != nil {
		t.Fatal(err)
	}
	if err := rate(other, start2.Add(15*time.Minute), "1000"); err != nil {
		t.Fatal(err)
	}
	stop.Run = event.Run
	stop.ID = "44444444-4444-4444-8444-444444444444"
	stop.At = start2.Add(30 * time.Minute)
	second = apply(stop)
	if second.Amount == nil || second.Amount.String() != "450.00" || len(second.Charges) != 2 {
		t.Fatal("split price", second)
	}
	before, err := s.Meters(ctx, admin)
	if err != nil || len(before) != 1 || before[0].Lifetime != 3900 {
		t.Fatal("lifetime usage", before, err)
	}
	if _, err = s.Service(ctx, admin, bson.NewObjectID(), machine, "Brush replacement", nil); err != nil {
		t.Fatal(err)
	}
	after, err := s.Meters(ctx, admin)
	if err != nil || after[0].Since != 0 || after[0].Lifetime != 3900 {
		t.Fatal("service reset lifetime", after, err)
	}
	// An issued line is immutable even when a supervisor corrects the underlying run.
	newStop := start.Add(30 * time.Minute)
	corrected, err := s.Review(ctx, supervisor, r.ID, store.Decision{Action: "correct", Reason: "verified actual stop", Stop: &newStop, Revision: r.Revision})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Review(ctx, supervisor, r.ID, store.Decision{Action: "approve", Reason: "reviewed correction", Revision: corrected.Revision})
	if err != nil {
		t.Fatal(err)
	}
	amended, err := s.Issue(ctx, admin, period)
	if err != nil || len(amended.Amendments) != 1 || amended.Total.String() != "350.00" || amended.Amendments[0].Total.String() != "300.00" || amended.Amendments[0].Lines[0].Delta.String() != "-50.00" || amended.Amendments[0].Lines[0].Seconds != -300 {
		t.Fatal("credit or original lost", amended, err)
	}
	again, err := s.Issue(ctx, admin, period)
	if err != nil || again.Version != 2 {
		t.Fatal("duplicated correction", err)
	}
	// Simultaneous online Start must admit only one machine run.
	event.At = now
	event.Offline = false
	results := make(chan error, 2)
	for i := 1; i <= 2; i++ {
		e := event
		e.ID = fmt.Sprintf("aaaaaaaa-aaaa-4aaa-8aaa-%012d", i)
		e.Run = e.ID
		go func() { _, err := s.ApplyEvent(ctx, operator, e); results <- err }()
	}
	one, two := <-results, <-results
	if (one == nil) == (two == nil) {
		t.Fatalf("concurrent starts: %v %v", one, two)
	}

	// A second independently captured offline start is kept for review, not discarded.
	offline := event
	offline.ID = "bbbbbbbb-bbbb-4bbb-8bbb-000000000010"
	offline.Run = offline.ID
	offline.Offline = true
	flagged := apply(offline)
	if flagged.Exclusive || len(flagged.Flags) == 0 {
		t.Fatal("concurrent offline capture did not enter exception handling")
	}
	// Move the test clock for these open sessions back beyond the configured threshold.
	if _, err = db.Collection("machine_sessions").UpdateMany(ctx, bson.M{"status": "running"}, bson.M{"$set": bson.M{"started_at": now.Add(-130 * time.Minute)}}); err != nil {
		t.Fatal(err)
	}
	if err = s.AutoClose(ctx); err != nil {
		t.Fatal(err)
	}
	var closed schema.Session
	if err = db.Collection("machine_sessions").FindOne(ctx, bson.M{"_id": offline.Run}).Decode(&closed); err != nil || closed.Stop == nil || closed.Exclusive || closed.Status != "review" {
		t.Fatal("missing stop not reviewed", err)
	}
	late := offline
	late.Action = "stop"
	late.ID = "cccccccc-cccc-4ccc-8ccc-000000000010"
	late.At = now.Add(-11 * time.Minute)
	recovered := apply(late)
	retried := apply(late)
	if recovered.DeviceStop == nil || !recovered.DeviceStop.Equal(late.At) || recovered.Revision != retried.Revision || !recovered.Stop.Equal(*closed.Stop) {
		t.Fatal("lost or duplicated late device stop")
	}
}
