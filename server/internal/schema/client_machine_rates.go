package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Rate struct {
	ID        bson.ObjectID   `bson:"version_id"`
	From      time.Time       `bson:"from"`
	Until     *time.Time      `bson:"until,omitempty"`
	Hourly    bson.Decimal128 `bson:"hourly"`
	Agreement string          `bson:"agreement"`
}

type RateCard struct {
	ID       bson.ObjectID `bson:"_id"`
	Client   bson.ObjectID `bson:"client_id"`
	Type     bson.ObjectID `bson:"machine_type_id"`
	Currency string        `bson:"currency"`
	Versions []Rate        `bson:"versions"`
}
