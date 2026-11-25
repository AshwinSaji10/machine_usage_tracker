package schema

import "go.mongodb.org/mongo-driver/v2/bson"

type Machine struct {
	ID           bson.ObjectID `bson:"_id"`
	AssetCode    string        `bson:"asset_code"`
	Name         string        `bson:"machine_name"`
	Type         string        `bson:"machine_type,omitempty"` // Legacy display name until the type ID is mapped.
	TypeID       bson.ObjectID `bson:"machine_type_id,omitempty"`
	PurchaseDate string        `bson:"purchase_date"` // Local calendar date.
	Make         string        `bson:"make,omitempty"`
	Model        string        `bson:"model,omitempty"`
	Serial       string        `bson:"serial_number,omitempty"`
}
