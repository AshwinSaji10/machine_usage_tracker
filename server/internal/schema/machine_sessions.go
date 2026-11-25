package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Charge struct {
	From    time.Time       `bson:"from" json:"from"`
	To      time.Time       `bson:"to" json:"to"`
	Version bson.ObjectID   `bson:"rate_version" json:"rateVersion"`
	Hourly  bson.Decimal128 `bson:"hourly" json:"hourly"`
}

type Audit struct {
	EventID      string        `bson:"event_id,omitempty" json:"eventId,omitempty"`
	DeviceAt     *time.Time    `bson:"device_at,omitempty" json:"deviceAt,omitempty"`
	Action       string        `bson:"action" json:"action"`
	Actor        bson.ObjectID `bson:"actor" json:"actor"`
	At           time.Time     `bson:"at" json:"at"`
	Reason       string        `bson:"reason" json:"reason"`
	PreviousStop *time.Time    `bson:"previous_stop,omitempty" json:"previousStop,omitempty"`
}

type Session struct {
	ID           string           `bson:"_id" json:"id"` // Offline-generated session identifier.
	Machine      bson.ObjectID    `bson:"machine_id" json:"machineId"`
	MachineName  string           `bson:"machine_name" json:"machineName"`
	Asset        string           `bson:"asset_code" json:"assetCode"`
	Operator     bson.ObjectID    `bson:"operator_id" json:"operatorId"`
	Site         bson.ObjectID    `bson:"site_id" json:"siteId"`
	SiteName     string           `bson:"site_name" json:"siteName"`
	Client       bson.ObjectID    `bson:"client_id" json:"clientId"`
	ClientName   string           `bson:"client_name" json:"clientName"`
	Type         bson.ObjectID    `bson:"machine_type_id" json:"machineTypeId"`
	Deployment   bson.ObjectID    `bson:"deployment_id" json:"deploymentId"`
	Start        time.Time        `bson:"started_at" json:"startedAt"`
	Stop         *time.Time       `bson:"stopped_at,omitempty" json:"stoppedAt,omitempty"`
	Received     time.Time        `bson:"start_received" json:"startReceived"`
	StopReceived *time.Time       `bson:"stop_received,omitempty" json:"stopReceived,omitempty"`
	StopEvent    string           `bson:"stop_event,omitempty" json:"-"`
	DeviceStop   *time.Time       `bson:"device_stop,omitempty" json:"deviceStop,omitempty"`
	Exclusive    bool             `bson:"exclusive" json:"-"`
	Status       string           `bson:"status" json:"status" enum:"running,pending,review,approved,rejected"`
	Flags        []string         `bson:"flags" json:"flags"`
	Charges      []Charge         `bson:"charges" json:"charges"`
	Currency     string           `bson:"currency" json:"currency"`
	Amount       *bson.Decimal128 `bson:"amount,omitempty" json:"amount"` // Fixed-point line total; exact rate and duration retained above.
	Priced       bool             `bson:"priced" json:"priced"`
	Audit        []Audit          `bson:"audit" json:"audit"`
	Revision     int64            `bson:"revision" json:"revision"`
}
