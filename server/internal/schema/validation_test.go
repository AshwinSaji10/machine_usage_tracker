package schema

import (
	"encoding/json"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func input(t *testing.T, body string) map[string]json.RawMessage {
	t.Helper()
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestRecordValidation(t *testing.T) {
	type item struct {
		ID    bson.ObjectID `bson:"_id"`
		Name  string        `bson:"name"`
		Count float64       `bson:"count"`
		Done  bool          `bson:"done"`
	}
	model := describe[item]("items")
	if _, err := model.Decode(input(t, `{"name":"hello","count":0,"done":false}`), bson.NewObjectID(), true); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`null`, `{}`, `{"name":" ","count":0,"done":false}`,
		`{"name":"hello","count":"0","done":false}`, `{"name":"hello","count":0,"done":false,"extra":true}`} {
		if _, err := model.Decode(input(t, body), bson.NewObjectID(), true); err == nil {
			t.Errorf("accepted invalid document: %s", body)
		}
	}
}

func TestUserStorageAndWireCompatibility(t *testing.T) {
	model, _ := Lookup("users")
	id := bson.NewObjectID()
	for _, present := range []bool{false, true} {
		original := bson.M{"_id": id, "name": "A", "email": "a"}
		fields := input(t, `{"name":"A","email":"a"}`)
		if present {
			original["phone_number"] = ""
			fields["phone_number"] = json.RawMessage(`""`)
		}
		record, err := model.Decode(fields, id, false)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := record.(*User); !ok {
			t.Fatalf("decoded into %T", record)
		}
		data, err := bson.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		var stored bson.M
		if err := bson.Unmarshal(data, &stored); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(stored, original) {
			t.Fatalf("stored %#v, want %#v", stored, original)
		}
		original["user_id"] = id
		if got := model.Document(record); !reflect.DeepEqual(got, original) {
			t.Fatalf("exposed %#v, want %#v", got, original)
		}
	}
	for _, field := range []string{`"phone_number":null`, `"Name":"unexpected"`, `"_id":"generated"`, `"user_id":"generated"`} {
		if _, err := model.Decode(input(t, `{"name":"A","email":"a",`+field+`}`), id, false); err == nil {
			t.Errorf("accepted %s", field)
		}
	}
}

func TestFrontendSchemaCompatibility(t *testing.T) {
	// Pin the public field names, order, required flags and selector metadata.
	const expectedJSON = `[
		{"name":"users","idField":"user_id","fields":[{"name":"name","type":"text","required":true},{"name":"email","type":"text","required":true},{"name":"phone_number","type":"text","required":false},{"name":"password","type":"password","required":false,"requiredOnCreate":true},{"name":"role","type":"reference","target":"roles","labelField":"role_name","required":false}]},
		{"name":"roles","idField":"role_id","fields":[{"name":"role_name","type":"text","required":true},{"name":"permissions","type":"references","target":"permissions","labelField":"permission_name","required":true}]},
		{"name":"permissions","idField":"permission_id","fields":[{"name":"permission_name","type":"text","required":true},{"name":"code","type":"text","required":false}]}
	]`
	var expected, got any
	if err := json.Unmarshal([]byte(expectedJSON), &expected); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(Collections())
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(wire, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("unexpected collection metadata: %+v", got)
	}
}
