package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type Assignment struct {
	ID     bson.ObjectID `bson:"_id"`
	User   bson.ObjectID `bson:"user_id"`
	Role   bson.ObjectID `bson:"role_id"`
	Scope  string        `bson:"scope" enum:"site,client,warehouse,company"`
	Target bson.ObjectID `bson:"scope_id,omitempty"`
}
