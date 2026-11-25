package api

import (
	"encoding/json"
	"net/http"

	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type recordEndpoint func(*http.Request, store.Records, bson.ObjectID) (int, any, error)

func (a *api) withRecords(handle recordEndpoint) endpoint {
	return func(r *http.Request) (int, any, error) {
		records, err := a.store.Records(r.Context(), r.PathValue("name"))
		if err != nil {
			return 0, nil, err
		}
		var id bson.ObjectID
		if raw := r.PathValue("id"); raw != "" {
			id, err = bson.ObjectIDFromHex(raw)
			if err != nil {
				return 0, nil, problem{400, "Invalid record ID."}
			}
		}
		return handle(r, records, id)
	}
}

func listRecords(_ *http.Request, records store.Records, _ bson.ObjectID) (int, any, error) {
	docs, err := records.List()
	return 200, docs, err
}

func getRecord(_ *http.Request, records store.Records, id bson.ObjectID) (int, any, error) {
	doc, err := records.Get(id)
	return 200, doc, err
}

func deleteRecord(_ *http.Request, records store.Records, id bson.ObjectID) (int, any, error) {
	return 204, nil, records.Delete(id)
}

func readRecord(r *http.Request) (map[string]json.RawMessage, error) {
	var doc map[string]json.RawMessage
	if err := decode(r, &doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func insertRecord(r *http.Request, records store.Records, _ bson.ObjectID) (int, any, error) {
	input, err := readRecord(r)
	if err != nil {
		return 0, nil, err
	}
	doc, err := records.Insert(input)
	return 201, doc, err
}

func replaceRecord(r *http.Request, records store.Records, id bson.ObjectID) (int, any, error) {
	input, err := readRecord(r)
	if err != nil {
		return 0, nil, err
	}
	doc, err := records.Replace(id, input)
	return 200, doc, err
}
