package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type Role struct {
	ID            bson.ObjectID `bson:"_id" alias:"role_id"`
	Name          string        `bson:"role_name"`
	PermissionIDs []string      `bson:"permissions" ref:"permissions.permission_name"`
}
