package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const MaxServiceImages = 6

type Service struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	Machine   bson.ObjectID `bson:"machine_id" json:"machineId"`
	At        time.Time     `bson:"serviced_at" json:"servicedAt"`
	By        bson.ObjectID `bson:"serviced_by" json:"servicedBy"`
	Notes     string        `bson:"notes" json:"notes"`
	ImageURLs []string      `bson:"image_urls,omitempty" json:"imageUrls,omitempty"`
}
