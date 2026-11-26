package collections

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/store"
)

// Keep legacy record-store regression coverage without publishing collection endpoints.

func legacyTestHandler(storage *store.Store) http.Handler {
	a := &controller{store: storage}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/collections", httpapi.Serve(a.list))
	mux.HandleFunc("GET /api/collections/{name}/records", httpapi.Serve(a.withRecords(listRecords)))
	mux.HandleFunc("POST /api/collections/{name}/records", httpapi.Serve(a.withRecords(insertRecord)))
	mux.HandleFunc("GET /api/collections/{name}/records/{id}", httpapi.Serve(a.withRecords(getRecord)))
	mux.HandleFunc("PUT /api/collections/{name}/records/{id}", httpapi.Serve(a.withRecords(replaceRecord)))
	mux.HandleFunc("DELETE /api/collections/{name}/records/{id}", httpapi.Serve(a.withRecords(deleteRecord)))
	return http.NewCrossOriginProtection().Handler(mux)
}
