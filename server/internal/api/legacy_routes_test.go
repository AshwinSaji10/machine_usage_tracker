package api

import (
	"net/http"

	"collectionmanager/internal/store"
)

// Keep legacy record-store regression coverage without publishing collection endpoints.

func LegacyTestHandler(storage *store.Store) http.Handler {
	a := &api{store: storage}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/collections", serve(a.list))
	mux.HandleFunc("GET /api/collections/{name}/records", serve(a.withRecords(listRecords)))
	mux.HandleFunc("POST /api/collections/{name}/records", serve(a.withRecords(insertRecord)))
	mux.HandleFunc("GET /api/collections/{name}/records/{id}", serve(a.withRecords(getRecord)))
	mux.HandleFunc("PUT /api/collections/{name}/records/{id}", serve(a.withRecords(replaceRecord)))
	mux.HandleFunc("DELETE /api/collections/{name}/records/{id}", serve(a.withRecords(deleteRecord)))
	return http.NewCrossOriginProtection().Handler(mux)
}
