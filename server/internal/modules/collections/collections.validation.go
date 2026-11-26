package collections

import (
	"encoding/json"
	"net/http"

	"collectionmanager/internal/httpapi"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func recordID(raw string) (bson.ObjectID, error) {
	if raw == "" {
		return bson.NilObjectID, nil
	}
	id, err := bson.ObjectIDFromHex(raw)
	if err != nil {
		return id, httpapi.Error(400, "Invalid record ID.")
	}
	return id, nil
}

func readRecord(r *http.Request) (map[string]json.RawMessage, error) {
	var doc map[string]json.RawMessage
	if err := httpapi.Decode(r, &doc); err != nil {
		return nil, err
	}
	return doc, nil
}
