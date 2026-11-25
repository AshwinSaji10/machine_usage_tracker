package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type Warehouse struct {
	ID      bson.ObjectID `bson:"_id"`
	Code    string        `bson:"code"`
	Name    string        `bson:"name"`
	Address string        `bson:"address"`
}
