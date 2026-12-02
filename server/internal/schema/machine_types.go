package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type MachineType struct {
	ID            bson.ObjectID `bson:"_id" json:"id"`
	Name          string        `bson:"name" json:"name"`
	ServiceHours  int64         `bson:"service_interval_hours,omitempty" json:"serviceIntervalHours"`
	MaxRunMinutes int64         `bson:"max_run_minutes,omitempty" json:"maxRunMinutes"`
}
