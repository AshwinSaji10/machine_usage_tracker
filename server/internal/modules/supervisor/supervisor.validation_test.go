package supervisor

import (
	"net/http/httptest"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestSupervisorQuery(t *testing.T) {
	site := bson.NewObjectID()
	r := httptest.NewRequest("GET", "/api/supervisor/queue?site="+site.Hex(), nil)
	q, err := supervisorQuery(r)
	if err != nil || q.Group != "exceptions" || q.Page != 1 || q.Site != site {
		t.Fatalf("unexpected defaults or site: %+v, %v", q, err)
	}
	for _, query := range []string{"page=0", "page=x", "site=invalid", "client=000000000000000000000000"} {
		r := httptest.NewRequest("GET", "/api/supervisor/queue?"+query, nil)
		if _, err := supervisorQuery(r); err == nil {
			t.Errorf("accepted invalid query %s", query)
		}
	}
}

func TestSupervisorDateRange(t *testing.T) {
	const day = "from=2026-12-02T18:30:00Z&to=2026-12-03T18:30:00Z"
	r := httptest.NewRequest("GET", "/api/supervisor/queue?group=reviewed&"+day, nil)
	q, err := supervisorQueueQuery(r)
	if err != nil || q.Dates == nil || q.Dates.To.Sub(q.Dates.From) != 24*time.Hour {
		t.Fatalf("unexpected date range: %+v, %v", q.Dates, err)
	}
	for _, query := range []string{
		"from=2026-12-02T18:30:00Z", "to=2026-12-03T18:30:00Z",
		"from=no-date&to=2026-12-03T18:30:00Z", "from=2026-12-04T18:30:00Z&to=2026-12-03T18:30:00Z",
		"from=2026-12-03T18:30:00Z&to=2026-12-03T18:30:00Z", "group=running&" + day,
	} {
		r := httptest.NewRequest("GET", "/api/supervisor/queue?"+query, nil)
		if _, err := supervisorQueueQuery(r); err == nil {
			t.Errorf("accepted invalid date range %s", query)
		}
	}
}
