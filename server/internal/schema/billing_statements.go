package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AdjustmentLine struct {
	Seconds int64           `bson:"delta_seconds" json:"seconds"`
	Run     Session         `bson:"run" json:"run"`
	Delta   bson.Decimal128 `bson:"delta" json:"delta"`
}

type Amendment struct {
	At    time.Time        `bson:"issued_at" json:"issuedAt"`
	By    bson.ObjectID    `bson:"issued_by" json:"issuedBy"`
	Lines []AdjustmentLine `bson:"lines" json:"lines"`
	Total bson.Decimal128  `bson:"revised_total" json:"revisedTotal"`
}

type Statement struct {
	Version    int64           `bson:"version" json:"version"`
	SessionIDs []string        `bson:"session_ids" json:"-"`
	Amendments []Amendment     `bson:"amendments" json:"amendments"`
	ID         string          `bson:"_id" json:"id"`
	Client     bson.ObjectID   `bson:"client_id" json:"clientId"`
	From       time.Time       `bson:"from" json:"from"`
	To         time.Time       `bson:"to" json:"to"`
	Issued     time.Time       `bson:"issued_at" json:"issuedAt"`
	Actor      bson.ObjectID   `bson:"issued_by" json:"issuedBy"`
	Lines      []Session       `bson:"lines" json:"lines"`
	Total      bson.Decimal128 `bson:"total" json:"total"`
	Currency   string          `bson:"currency" json:"currency"`
}
