package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// A timeline is a single atomic document. Each entry ends at the next entry.
type Placement struct {
	ID        bson.ObjectID `bson:"deployment_id"`
	From      time.Time     `bson:"from"`
	Site      bson.ObjectID `bson:"site_id,omitempty"`
	Warehouse bson.ObjectID `bson:"warehouse_id,omitempty"`
	Custody   string        `bson:"custody"`
}

type Deployments struct {
	Machine bson.ObjectID `bson:"_id"`
	Periods []Placement   `bson:"periods"`
}
