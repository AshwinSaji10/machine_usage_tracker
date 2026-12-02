package supervisor

import (
	"net/http/httptest"
	"testing"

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
