package billing_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"collectionmanager/internal/api"
	"collectionmanager/internal/modules/internal/testutil"
	"collectionmanager/internal/schema"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestHospitalScopesAndBilling(t *testing.T) {
	ctx, db := testutil.Database(t)
	storage := store.New(db)
	if err := storage.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	files, err := storage.SetupHospitals(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	credentials, err := os.ReadFile(files.Credentials)
	if err != nil {
		t.Fatal(err)
	}
	passwords := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(credentials)), "\n") {
		fields := strings.Fields(line)
		passwords[fields[0]] = fields[1]
	}
	handler := api.New(storage, nil)
	request := func(cookie *http.Cookie, method, path string, data any, want int, dest any) *http.Cookie {
		t.Helper()
		body, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		if dest != nil {
			if err := json.Unmarshal(w.Body.Bytes(), dest); err != nil {
				t.Fatal(err)
			}
		}
		for _, c := range w.Result().Cookies() {
			return c
		}
		return nil
	}
	login := func(account string) (*http.Cookie, bson.ObjectID) {
		t.Helper()
		email := account + "@example.test"
		var identity store.Identity
		cookie := request(nil, "POST", "/api/auth/login", map[string]string{"email": email, "password": passwords[email]}, 200, &identity)
		return cookie, identity.ID
	}
	billing, _ := login("billing.admin")
	var catalog store.BillingCatalog
	request(billing, "GET", "/api/billing/catalog", nil, 200, &catalog)
	if len(catalog.Clients) != 2 || len(catalog.Machines) != 5 {
		t.Fatalf("unexpected billing fleet: %+v", catalog)
	}
	machines := map[string]bson.ObjectID{}
	for _, m := range catalog.Machines {
		machines[m.AssetCode] = m.ID
	}
	clients := map[string]bson.ObjectID{}
	for _, client := range catalog.Clients {
		clients[client.Name] = client.ID
	}
	sunrise, operator := login("sunrise.operator")
	kims, _ := login("kims.operator")
	sunriseNames := map[string]string{"SCB-014": "Battery scrubber", "VAC-027": "Wet/dry vacuum", "VAC-031": "Wet/dry vacuum"}
	for _, item := range []struct {
		cookie *http.Cookie
		count  int
		other  string
	}{{sunrise, 3, "SCB-042"}, {kims, 2, "SCB-014"}} {
		var options []store.MachineOption
		request(item.cookie, "GET", "/api/operator/machines", nil, 200, &options)
		if len(options) != item.count {
			t.Fatalf("unexpected machine list: %+v", options)
		}
		if item.cookie == sunrise {
			for _, machine := range options {
				var scanned store.MachineOption
				request(sunrise, "GET", "/api/operator/machines/by-code?code="+machine.AssetCode, nil, 200, &scanned)
				if machine.Name != sunriseNames[machine.AssetCode] || machine.SiteName != "Sunrise Multispeciality Hospital" || scanned != machine {
					t.Fatalf("incorrect Sunrise label in list or QR lookup: %+v, %+v", machine, scanned)
				}
			}
		}
		request(item.cookie, "GET", "/api/operator/machines/by-code?code="+item.other, nil, 404, nil)
	}
	request(sunrise, "GET", "/api/billing/catalog", nil, 403, nil)
	start := store.UsageEvent{ID: "10000000-0000-4000-8000-000000000001", Run: "10000000-0000-4000-8000-000000000001", Action: "start", Machine: machines["SCB-042"], At: time.Now().UTC(), ExpectedUser: operator}
	request(sunrise, "POST", "/api/operator/events", start, 403, nil)
	start.Offline = true
	request(sunrise, "POST", "/api/operator/events", start, 403, nil)

	supervisor, supervisorID := login("sunrise.supervisor")
	kimsSupervisor, _ := login("kims.supervisor")
	var sessions struct {
		Sessions []schema.Session `json:"sessions"`
	}
	request(supervisor, "GET", "/api/supervisor/sessions", nil, 200, &sessions)
	if len(sessions.Sessions) != 2 {
		t.Fatalf("unexpected supervisor sessions: %+v", sessions)
	}
	for _, r := range sessions.Sessions {
		if r.ClientName != "Sunrise Multispeciality Hospital" {
			t.Fatal("supervisor saw a different hospital")
		}
	}
	var queue store.QueuePage
	request(supervisor, "GET", "/api/supervisor/queue?group=ready", nil, 200, &queue)
	if len(queue.Rows) != 1 || queue.Rows[0].SiteName != "Sunrise Multispeciality Hospital" {
		t.Fatalf("unexpected Sunrise queue: %+v", queue.Rows)
	}
	request(kimsSupervisor, "GET", "/api/supervisor/queue?group=ready", nil, 200, &queue)
	if len(queue.Rows) != 1 || queue.Rows[0].SiteName != "KIMS Multispeciality Hospital" {
		t.Fatalf("unexpected KIMS queue: %+v", queue.Rows)
	}
	var totals []store.FinancialTotal
	request(supervisor, "GET", "/api/supervisor/totals?client="+clients["KIMS Multispeciality Hospital"].Hex(), nil, 200, &totals)
	if len(totals) != 0 {
		t.Fatalf("supervisor saw totals for the other client: %+v", totals)
	}
	foreignID := "d3b00000-0000-4000-8000-000000000021"
	request(supervisor, "GET", "/api/supervisor/sessions/"+foreignID, nil, 404, nil)
	request(supervisor, "POST", "/api/supervisor/sessions/"+foreignID+"/review", store.Decision{Action: "reject", Reason: "Incorrect run", Revision: 2}, 403, nil)

	request(billing, "GET", "/api/billing/sessions", nil, 200, &sessions)
	if len(sessions.Sessions) != 4 {
		t.Fatalf("billing should see sessions from both hospitals, got %d", len(sessions.Sessions))
	}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for _, client := range catalog.Clients {
		var statement schema.Statement
		request(billing, "POST", "/api/billing/statements", store.StatementRequest{Client: client.ID, From: from, To: from.AddDate(0, 1, 0)}, 200, &statement)
		if len(statement.Lines) != 1 || statement.Lines[0].Client != client.ID || statement.Lines[0].Status != "approved" {
			t.Fatalf("unexpected statement: %+v", statement)
		}
	}
	again, err := storage.SetupHospitals(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if again.Backup != "" || again.Credentials != "" {
		t.Fatalf("unexpected files on rerun: %+v", again)
	}
	for collection, want := range map[string]int64{"machines": 5, "users": 5, "role_assignments": 5, "machine_sessions": 4, "billing_statements": 2} {
		count, err := db.Collection(collection).CountDocuments(ctx, bson.M{})
		if err != nil || count != want {
			t.Fatalf("%s count got %d, want %d, err=%v", collection, count, want, err)
		}
	}
	// Simulate an existing database with both legacy unique indexes.
	for _, field := range []string{"session_ids", "lines._id"} {
		if _, err := db.Collection("billing_statements").Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: field, Value: 1}}, Options: options.Index().SetUnique(true),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := storage.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	kimsClient := clients["KIMS Multispeciality Hospital"]
	fullPeriod := store.StatementRequest{Client: kimsClient, From: from, To: from.AddDate(0, 1, 0)}
	overlapPeriod := store.StatementRequest{Client: kimsClient, From: from.AddDate(0, 0, 27), To: fullPeriod.To}
	var original, overlap, retrieved schema.Statement
	request(billing, "POST", "/api/billing/statements", fullPeriod, 200, &original)
	request(billing, "POST", "/api/billing/statements", overlapPeriod, 200, &overlap)
	request(billing, "POST", "/api/billing/statements", overlapPeriod, 200, &retrieved)
	if original.ID == overlap.ID || overlap.ID != retrieved.ID || len(original.Lines) != 1 || len(overlap.Lines) != 1 ||
		original.Lines[0].ID != overlap.Lines[0].ID || original.Total != overlap.Total || overlap.Total != retrieved.Total {
		t.Fatalf("overlapping range or re-download returned unexpected statements")
	}
	request(sunrise, "GET", "/api/operator/machines/by-code?code=VAC-031", nil, 200, nil)
	start.Machine, start.Offline, start.At = machines["VAC-031"], false, time.Now().UTC().Truncate(time.Second)
	request(sunrise, "POST", "/api/operator/events", start, 200, nil)
	stop := start
	stop.ID, stop.Action, stop.At = "10000000-0000-4000-9000-000000000001", "stop", start.At.Add(time.Second)
	var completed schema.Session
	request(sunrise, "POST", "/api/operator/events", stop, 200, &completed)
	if completed.ID != start.Run || completed.MachineName != "Wet/dry vacuum" || completed.SiteName != "Sunrise Multispeciality Hospital" || completed.Stop == nil || completed.Stop.Sub(completed.Start) != time.Second {
		t.Fatalf("unexpected facility-level run: %+v", completed)
	}
	request(supervisor, "POST", "/api/supervisor/sessions/"+completed.ID+"/review", store.Decision{
		Action: "approve", Revision: completed.Revision,
	}, 200, nil)

	const readyID = "d3b00000-0000-4000-8000-000000000011"
	var approvals []store.ApprovalResult
	request(supervisor, "POST", "/api/supervisor/approvals", struct {
		Items []store.ApprovalItem `json:"items"`
	}{Items: []store.ApprovalItem{{ID: readyID, Revision: 2}}}, 200, &approvals)
	if len(approvals) != 1 || !approvals[0].Approved {
		t.Fatalf("bulk approval failed: %+v", approvals)
	}
	for _, id := range []string{completed.ID, readyID} {
		var approved schema.Session
		request(supervisor, "GET", "/api/supervisor/sessions/"+id, nil, 200, &approved)
		if approved.Status != "approved" || approved.Flags == nil || len(approved.Flags) != 0 {
			t.Fatalf("approval did not persist with an empty flags array: %+v", approved)
		}
		if last := approved.Audit[len(approved.Audit)-1]; last.Action != "approve" || last.Actor != supervisorID {
			t.Fatalf("missing supervisor approval audit: %+v", last)
		}
	}

	request(kimsSupervisor, "POST", "/api/supervisor/sessions/"+foreignID+"/review", store.Decision{
		Action: "escalate", Revision: 2, Reason: "Confirm the work log",
	}, 200, nil)
	var rejected schema.Session
	request(billing, "POST", "/api/billing/sessions/"+foreignID+"/resolve", store.Decision{
		Action: "reject", Revision: 3, Reason: "Could not verify the work log",
	}, 200, &rejected)
	if rejected.Status != "rejected" || rejected.Flags == nil || len(rejected.Flags) != 0 {
		t.Fatalf("rejecting an escalation must leave an empty flags array: %+v", rejected)
	}
}
