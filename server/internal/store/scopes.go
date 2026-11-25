package store

import (
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"slices"
)

const ReviewPermission = "machine.sessions.approve"
const BillingPermission = "machine.billing.issue"
const ServicePermission = "machine.maintenance.record"

var ErrScope = errors.New("access outside assigned scope")
var ErrConflict = errors.New("conflict")

type Grant struct {
	Permission, Scope string
	Target            bson.ObjectID
}

func (u Identity) allows(code string, client, site bson.ObjectID) bool {
	for _, g := range u.Grants {
		if g.Permission != code {
			continue
		}
		if g.Scope == "company" || (g.Scope == "client" && !client.IsZero() && g.Target == client) || (g.Scope == "site" && !site.IsZero() && g.Target == site) {
			return true
		}
	}
	return false
}

func (u Identity) clientBilling(client bson.ObjectID) bool {
	return u.allows(BillingPermission, client, bson.NilObjectID)
}

func (u Identity) scopeFilter(code string) bson.M {
	clients, sites := []bson.ObjectID{}, []bson.ObjectID{}
	for _, g := range u.Grants {
		if g.Permission != code {
			continue
		}
		switch g.Scope {
		case "company":
			return bson.M{}
		case "client":
			clients = append(clients, g.Target)
		case "site":
			sites = append(sites, g.Target)
		}
	}
	return bson.M{"$or": bson.A{bson.M{"site_id": bson.M{"$in": sites}}, bson.M{"client_id": bson.M{"$in": clients}}}}
}

func hasPermission(u Identity, p string) bool { return slices.Contains(u.Permissions, p) }
