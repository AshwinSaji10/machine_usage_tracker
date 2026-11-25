package store

import (
	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var bsonTypes = map[string]string{"text": "string", "number": "double", "boolean": "bool"}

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
