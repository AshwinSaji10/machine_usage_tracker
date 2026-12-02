package catalog

import (
	"net/http"

	"collectionmanager/internal/modules/auth"
	"collectionmanager/internal/store"
)

func RegisterRoutes(mux *http.ServeMux, storage *store.Store, access *auth.Sessions) {
	c := &controller{store: storage}
	mux.HandleFunc("POST /api/catalog/rates", access.Require(store.ManagePermission, c.addRate))
	mux.HandleFunc("POST /api/catalog/transfers", access.Require(store.ManagePermission, c.transfer))
	mux.HandleFunc("POST /api/catalog/master/{kind}", access.Require(store.ManagePermission, c.createMaster))
	mux.HandleFunc("GET /api/catalog/machine-types", access.Require(store.ManagePermission, c.machineTypes))
	mux.HandleFunc("PATCH /api/catalog/machine-types/{id}", access.Require(store.ManagePermission, c.setMachineTypeServiceHours))
}
