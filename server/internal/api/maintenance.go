package api

import (
	"net/http"

	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (a *api) maintenanceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/maintenance/meters", a.protected(store.ServicePermission, func(r *http.Request, u store.Identity) (int, any, error) {
		rows, err := a.store.Meters(r.Context(), u)
		return 200, rows, err
	}))
	mux.HandleFunc("POST /api/maintenance/services", a.protected(store.ServicePermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var input struct {
			Machine bson.ObjectID `json:"machineId"`
			Notes   string        `json:"notes"`
		}
		if err := decode(r, &input); err != nil {
			return 0, nil, err
		}
		entry, err := a.store.Service(r.Context(), u, input.Machine, input.Notes)
		return 201, entry, err
	}))
}
