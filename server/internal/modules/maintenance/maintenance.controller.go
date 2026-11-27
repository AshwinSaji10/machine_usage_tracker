package maintenance

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type controller struct{ store *store.Store }

func (c *controller) meters(r *http.Request, u store.Identity) (int, any, error) {
	rows, err := c.store.Meters(r.Context(), u)
	return 200, rows, err
}

func (c *controller) recordService(r *http.Request, u store.Identity) (int, any, error) {
	var input struct {
		Machine bson.ObjectID `json:"machineId"`
		Notes   string        `json:"notes"`
	}
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	entry, err := c.store.Service(r.Context(), u, input.Machine, input.Notes)
	return 201, entry, err
}

func (c *controller) serviceHistory(r *http.Request, u store.Identity) (int, any, error) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		return 0, nil, httpapi.Error(400, "Invalid machine ID.")
	}
	rows, err := c.store.ServiceHistory(r.Context(), u, id)
	return 200, rows, err
}
