package store

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var bsonTypes = map[string]string{"text": "string", "number": "double", "boolean": "bool"}

func (s *Store) Initialize(ctx context.Context) error {
	db := s.db
	meta := db.Collection("_manager")
	marker := bson.M{"_id": "initialized"}
	var state struct {
		Version int `bson:"version"`
	}
	err := meta.FindOne(ctx, marker).Decode(&state)
	empty := errors.Is(err, mongo.ErrNoDocuments)
	if err != nil && !empty {
		return err
	}

	seen := map[string]bool{}
	for _, c := range schema.Collections() {
		if seen[c.Name] {
			return fmt.Errorf("duplicate Go collection definition %q", c.Name)
		}
		seen[c.Name] = true
		if err := c.Validate(); err != nil {
			return fmt.Errorf("invalid Go schema for %q: %w", c.Name, err)
		}
		if err := s.applySchema(ctx, c, state.Version < 3); err != nil {
			return fmt.Errorf("apply schema for %q: %w", c.Name, err)
		}
	}
	if err := s.initializeOperatorAccess(ctx); err != nil {
		return err
	}
	if err := s.initializeTracking(ctx); err != nil {
		return err
	}
	if state.Version < 3 {
		_, err = meta.UpdateOne(ctx, marker, bson.M{"$max": bson.M{"version": 3}}, options.UpdateOne().SetUpsert(true))
		return err
	}
	return nil
}

// Install the code-defined rules before serving requests, including on existing databases.
func (s *Store) applySchema(ctx context.Context, c schema.Collection, upgradeLegacy bool) error {
	rules := validator(c)
	err := s.db.CreateCollection(ctx, c.Name, options.CreateCollection().SetValidator(rules))
	var cmd mongo.CommandError
	if err != nil && (!errors.As(err, &cmd) || !cmd.HasErrorCode(48)) {
		return err
	}
	if err := s.db.RunCommand(ctx, bson.D{
		{Key: "collMod", Value: c.Name},
		{Key: "validator", Value: rules},
		{Key: "validationLevel", Value: "strict"},
		{Key: "validationAction", Value: "error"},
	}).Err(); err != nil {
		return err
	}

	collection := s.db.Collection(c.Name)
	if upgradeLegacy && c.Name == "users" {
		// Renaming is atomic per record. Leave ambiguous or incompatible data for an explicit migration.
		_, err := collection.UpdateMany(ctx,
			bson.M{"phone": bson.M{"$type": "string"}, "phone_number": bson.M{"$exists": false}},
			bson.M{"$rename": bson.M{"phone": "phone_number"}})
		if err != nil {
			return fmt.Errorf("migrate users.phone to phone_number: %w", err)
		}
	}
	// collMod validates future writes only. Catch old data before an editor can discard unknown fields.
	var row struct {
		ID any `bson:"_id"`
	}
	err = collection.FindOne(ctx, bson.M{"$nor": bson.A{rules}},
		options.FindOne().SetProjection(bson.M{"_id": 1})).Decode(&row)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("record %v does not match the Go schema; migrate its fields before restarting", row.ID)
}

// The same BSON tags drive decoding and MongoDB's strict write validators.
func documentRule(t reflect.Type) bson.M {
	switch t {
	case reflect.TypeFor[time.Time]():
		return bson.M{"bsonType": "date"}
	case reflect.TypeFor[bson.ObjectID]():
		return bson.M{"bsonType": "objectId"}
	case reflect.TypeFor[bson.Decimal128]():
		return bson.M{"bsonType": "decimal"}
	}
	switch t.Kind() {
	case reflect.Pointer:
		return documentRule(t.Elem())
	case reflect.Slice:
		return bson.M{"bsonType": "array", "items": documentRule(t.Elem())}
	case reflect.String:
		return bson.M{"bsonType": "string"}
	case reflect.Int64:
		return bson.M{"bsonType": "long"}
	case reflect.Bool:
		return bson.M{"bsonType": "bool"}
	case reflect.Struct:
		props := bson.M{}
		required := bson.A{}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			name, option, _ := strings.Cut(f.Tag.Get("bson"), ",")
			rule := documentRule(f.Type)
			if enum := f.Tag.Get("enum"); enum != "" {
				rule["enum"] = strings.Split(enum, ",")
			}
			props[name] = rule
			if option != "omitempty" {
				required = append(required, name)
			}
		}
		return bson.M{"bsonType": "object", "properties": props, "required": required, "additionalProperties": false}
	default:
		panic("unsupported tracking field " + t.String())
	}
}

func timelineRule(field string) bson.M {
	dates := bson.M{"$map": bson.M{"input": "$" + field, "as": "p", "in": "$$p.from"}}
	return bson.M{"$and": bson.A{
		bson.M{"$eq": bson.A{dates, bson.M{"$sortArray": bson.M{"input": dates, "sortBy": 1}}}},
		bson.M{"$eq": bson.A{bson.M{"$size": dates}, bson.M{"$size": bson.M{"$setUnion": bson.A{dates, bson.A{}}}}}},
	}}
}

func (s *Store) initializeTracking(ctx context.Context) error {
	types := map[string]any{
		"clients":              schema.Client{},
		"sites":                schema.Site{},
		"warehouses":           schema.Warehouse{},
		"machine_types":        schema.MachineType{},
		"machines":             schema.Machine{},
		"client_machine_rates": schema.RateCard{},
		"machine_deployments":  schema.Deployments{},
		"role_assignments":     schema.Assignment{},
		"machine_sessions":     schema.Session{},
		"billing_statements":   schema.Statement{},
		"maintenance_services": schema.Service{},
	}
	for name, model := range types {
		rule := documentRule(reflect.TypeOf(model))
		rules := bson.M{"$jsonSchema": rule}
		switch name {
		case "machine_deployments":
			placements := rule["properties"].(bson.M)["periods"].(bson.M)["items"].(bson.M)
			placements["oneOf"] = bson.A{bson.M{"required": bson.A{"site_id"}}, bson.M{"required": bson.A{"warehouse_id"}}}
			rules["$expr"] = timelineRule("periods")
		case "client_machine_rates":
			version := rule["properties"].(bson.M)["versions"].(bson.M)["items"].(bson.M)["properties"].(bson.M)
			version["hourly"] = bson.M{"bsonType": "decimal", "minimum": 0}
			rules["$expr"] = timelineRule("versions")
			rule["properties"].(bson.M)["currency"] = bson.M{"enum": bson.A{"INR"}}
		case "role_assignments":
			rule["oneOf"] = bson.A{bson.M{"properties": bson.M{"scope": bson.M{"enum": bson.A{"company"}}}, "not": bson.M{"required": bson.A{"scope_id"}}}, bson.M{"properties": bson.M{"scope": bson.M{"enum": bson.A{"site", "client", "warehouse"}}}, "required": bson.A{"scope_id"}}}
		case "maintenance_services":
			if urls, ok := rule["properties"].(bson.M)["image_urls"].(bson.M); ok {
				urls["maxItems"] = schema.MaxServiceImages
			}
		}
		err := s.db.CreateCollection(ctx, name, options.CreateCollection().SetValidator(rules))
		var cmd mongo.CommandError
		if err != nil && (!errors.As(err, &cmd) || !cmd.HasErrorCode(48)) {
			return fmt.Errorf("create %s: %w", name, err)
		}
		if err = s.db.RunCommand(ctx, bson.D{{Key: "collMod", Value: name}, {Key: "validator", Value: rules}, {Key: "validationLevel", Value: "strict"}, {Key: "validationAction", Value: "error"}}).Err(); err != nil {
			return fmt.Errorf("validate %s: %w", name, err)
		}
	}
	type index struct {
		collection     string
		fields         string
		unique, active bool
	}
	for _, i := range []index{
		{"clients", "code", true, false},
		{"sites", "client_id code", true, false},
		{"warehouses", "code", true, false},
		{"machine_types", "name", true, false},
		{"client_machine_rates", "client_id machine_type_id", true, false},
		{"role_assignments", "user_id role_id scope scope_id", true, false},
		{"machine_sessions", "machine_id", true, true},
		{"machine_sessions", "operator_id", true, true},
		{"machine_sessions", "operator_id started_at", false, false},
		{"machine_sessions", "machine_id started_at", false, false},
		{"machine_sessions", "site_id started_at", false, false},
		{"machine_sessions", "client_id status stopped_at", false, false},
		{"maintenance_services", "machine_id serviced_at", false, false},
		{"maintenance_services", "serviced_by serviced_at", false, false},
	} {
		keys := bson.D{}
		for _, f := range strings.Fields(i.fields) {
			keys = append(keys, bson.E{Key: f, Value: 1})
		}
		opt := options.Index().SetUnique(i.unique)
		if i.active {
			opt.SetPartialFilterExpression(bson.M{"exclusive": true})
		}
		if _, err := s.db.Collection(i.collection).Indexes().CreateOne(ctx, mongo.IndexModel{Keys: keys, Options: opt}); err != nil {
			return err
		}
	}
	// Older databases allowed a session to appear on only one statement.
	// Keep the statements and their session references, and drop that restriction.
	for _, name := range []string{"session_ids_1", "lines._id_1"} {
		err := s.db.RunCommand(ctx, bson.D{{Key: "dropIndexes", Value: "billing_statements"}, {Key: "index", Value: name}}).Err()
		var indexErr mongo.CommandError
		if err != nil && (!errors.As(err, &indexErr) || !indexErr.HasErrorCode(27)) {
			return fmt.Errorf("remove legacy billing index %s: %w", name, err)
		}
	}
	for code, label := range map[string]string{OperatePermission: "Operate machines", ReviewPermission: "Approve machine usage", BillingPermission: "Issue client statements", ServicePermission: "Record machine service", ManagePermission: "Manage tracking masters"} {
		if _, err := s.seedRecord(ctx, "permissions", bson.M{"code": code}, bson.M{"permission_name": label}); err != nil {
			return err
		}
	}
	if _, err := s.db.Collection("machine_sessions").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "stop_event", Value: 1}}, Options: options.Index().SetUnique(true).SetSparse(true)}); err != nil {
		return err
	}
	// Only an exact legacy type label can supply a machine type. A city name
	// alone can never supply either a client ID or a deployment.
	legacy := s.db.Collection("machines")
	cur, err := legacy.Find(ctx, bson.M{"machine_type_id": bson.M{"$exists": false}, "machine_type": bson.M{"$type": "string", "$ne": ""}})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var m schema.Machine
		if err := cur.Decode(&m); err != nil {
			return err
		}
		id, err := s.seedRecord(ctx, "machine_types", bson.M{"name": m.Type}, bson.M{})
		if err != nil {
			return err
		}
		if _, err = legacy.UpdateOne(ctx, bson.M{"_id": m.ID, "machine_type": m.Type, "machine_type_id": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"machine_type_id": id}}); err != nil {
			return err
		}
	}
	return cur.Err()
}

func validator(c schema.Collection) bson.M {
	props := bson.D{{Key: "_id", Value: bson.M{"bsonType": "objectId"}}}
	required := []string{"_id"}
	for _, f := range c.Fields {
		rule := bson.M{"bsonType": bsonTypes[f.Type]}
		switch f.Type {
		case "password":
			props = append(props, bson.E{Key: f.StoredAs, Value: bson.M{
				"bsonType": "string", "pattern": `^\$2[aby]\$[0-9]{2}\$[./A-Za-z0-9]{53}$`,
			}})
			continue
		case "reference":
			rule = bson.M{"bsonType": "string", "pattern": schema.ReferencePattern}
		case "references":
			rule = bson.M{"bsonType": "array", "uniqueItems": true, "items": bson.M{"bsonType": "string", "pattern": schema.ReferencePattern}}
			if f.Required {
				rule["minItems"] = 1
			}
		}
		if f.Required {
			required = append(required, f.Name)
			if f.Type == "text" {
				rule["pattern"] = `\S`
			}
		}
		props = append(props, bson.E{Key: f.Name, Value: rule})
	}
	return bson.M{"$jsonSchema": bson.M{"bsonType": "object", "additionalProperties": false, "properties": props, "required": required}}
}
