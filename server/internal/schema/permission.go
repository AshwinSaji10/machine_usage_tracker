package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type Permission struct {
	ID   bson.ObjectID `bson:"_id" alias:"permission_id"`
	Name string        `bson:"permission_name"`
	Code *string       `bson:"code,omitempty"`
}
