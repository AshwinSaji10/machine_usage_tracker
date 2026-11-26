package catalog

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/store"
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
