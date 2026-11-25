package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type Site struct {
	ID       bson.ObjectID `bson:"_id"`
	ClientID bson.ObjectID `bson:"client_id"`
	Code     string        `bson:"code"`
	Name     string        `bson:"name"`
	Address  string        `bson:"address"`
	Timezone string        `bson:"timezone"`
	Active   bool          `bson:"active"`
}
