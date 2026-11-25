package api

import (
	"net/http"

	"collectionmanager/internal/store"
)

func (a *api) catalogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/catalog/rates", a.protected(store.ManagePermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var input store.RateChange
		if err := decode(r, &input); err != nil {
			return 0, nil, err
		}
		return 204, nil, a.store.AddRate(r.Context(), u, input)
	}))
	mux.HandleFunc("POST /api/catalog/transfers", a.protected(store.ManagePermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var input store.Transfer
		if err := decode(r, &input); err != nil {
			return 0, nil, err
		}
		return 204, nil, a.store.Transfer(r.Context(), u, input)
	}))
	mux.HandleFunc("POST /api/catalog/master/{kind}", a.protected(store.ManagePermission, func(r *http.Request, u store.Identity) (int, any, error) {
		var in store.MasterInput
		if err := decode(r, &in); err != nil {
			return 0, nil, err
		}
		id, err := a.store.CreateMaster(r.Context(), u, r.PathValue("kind"), in)
		return 201, map[string]any{"id": id}, err
	}))
}
