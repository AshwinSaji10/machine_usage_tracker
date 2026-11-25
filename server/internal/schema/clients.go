package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type Client struct {
	ID     bson.ObjectID `bson:"_id"`
	Code   string        `bson:"code"`
	Name   string        `bson:"name"`
	Active bool          `bson:"active"`
}
