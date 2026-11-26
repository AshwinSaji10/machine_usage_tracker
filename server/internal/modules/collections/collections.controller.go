package collections

import (
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/schema"
	"collectionmanager/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type controller struct{ store *store.Store }

func (c *controller) list(_ *http.Request) (int, any, error) {
	return 200, schema.Collections(), nil
}

type recordEndpoint func(*http.Request, store.Records, bson.ObjectID) (int, any, error)

func (c *controller) withRecords(handle recordEndpoint) httpapi.Endpoint {
	return func(r *http.Request) (int, any, error) {
		records, err := c.store.Records(r.Context(), r.PathValue("name"))
		if err != nil {
			return 0, nil, err
		}
		id, err := recordID(r.PathValue("id"))
		if err != nil {
			return 0, nil, err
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
