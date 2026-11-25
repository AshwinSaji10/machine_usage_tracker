package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type MachineType struct {
	ID            bson.ObjectID `bson:"_id"`
	Name          string        `bson:"name"`
	ServiceHours  int64         `bson:"service_interval_hours,omitempty"`
	MaxRunMinutes int64         `bson:"max_run_minutes,omitempty"`
}
