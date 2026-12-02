package catalog

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type controller struct{ store *store.Store }

func (c *controller) addRate(r *http.Request, u store.Identity) (int, any, error) {
	var input store.RateChange
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	return 204, nil, c.store.AddRate(r.Context(), u, input)
}

func (c *controller) transfer(r *http.Request, u store.Identity) (int, any, error) {
	var input store.Transfer
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	return 204, nil, c.store.Transfer(r.Context(), u, input)
}

func (c *controller) createMaster(r *http.Request, u store.Identity) (int, any, error) {
	var in store.MasterInput
	if err := httpapi.Decode(r, &in); err != nil {
		return 0, nil, err
	}
	id, err := c.store.CreateMaster(r.Context(), u, r.PathValue("kind"), in)
	return 201, map[string]any{"id": id}, err
}

func (c *controller) machineTypes(r *http.Request, u store.Identity) (int, any, error) {
	rows, err := c.store.MachineTypes(r.Context(), u)
	return 200, rows, err
}

func (c *controller) setMachineTypeServiceHours(r *http.Request, u store.Identity) (int, any, error) {
	id, err := bson.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		return 0, nil, httpapi.Error(400, "Invalid machine type ID.")
	}
	var input struct {
		ServiceIntervalHours int64 `json:"serviceIntervalHours"`
	}
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	row, err := c.store.SetMachineTypeServiceHours(r.Context(), u, id, input.ServiceIntervalHours)
	return 200, row, err
}
