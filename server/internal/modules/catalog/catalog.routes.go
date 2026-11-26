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
}
