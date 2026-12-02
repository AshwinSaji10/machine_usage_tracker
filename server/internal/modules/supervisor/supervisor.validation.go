package supervisor

import (
	"net/http"
	"strconv"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func supervisorQuery(r *http.Request) (store.QueueQuery, error) {
	values := r.URL.Query()
	q := store.QueueQuery{Group: values.Get("group"), Page: 1}
	if q.Group == "" {
		q.Group = "exceptions"
	}
	if page := values.Get("page"); page != "" {
		n, err := strconv.Atoi(page)
		if err != nil || n < 1 {
			return q, httpapi.Error(400, "Invalid page.")
		}
		q.Page = n
	}
	for name, target := range map[string]*bson.ObjectID{"client": &q.Client, "site": &q.Site} {
		if raw := values.Get(name); raw != "" {
			id, err := bson.ObjectIDFromHex(raw)
			if err != nil || id.IsZero() {
				return q, httpapi.Error(400, "Invalid "+name+" filter.")
			}
			*target = id
		}
	}
	return q, nil
}
