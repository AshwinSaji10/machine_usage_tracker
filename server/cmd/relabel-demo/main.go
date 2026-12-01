// Relabel known local demo catalog records to believable hospital floor-care names.
// Usage: go run ./cmd/relabel-demo
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(env("MONGODB_URI", "mongodb://127.0.0.1:27017")).SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())

	db := client.Database(env("MONGODB_DATABASE", "collection_manager"))
	fmt.Println("relabeling demo catalog in", db.Name())

	if err := relabelClients(ctx, db); err != nil {
		return err
	}
	if err := relabelSites(ctx, db); err != nil {
		return err
	}
	if err := relabelTypes(ctx, db); err != nil {
		return err
	}
	if err := relabelMachines(ctx, db); err != nil {
		return err
	}
	if err := relabelDeployments(ctx, db); err != nil {
		return err
	}
	if err := relabelRates(ctx, db); err != nil {
		return err
	}
	fmt.Println("done.")
	return nil
}

func relabelClients(ctx context.Context, db *mongo.Database) error {
	filter := bson.M{"$or": []bson.M{
		{"code": "DEMO-XYZ"},
		{"code": "SUNRISE-HSP"},
		{"name": bson.M{"$regex": "Hospital XYZ", "$options": "i"}},
		{"name": bson.M{"$regex": "Meridian", "$options": "i"}},
		{"name": bson.M{"$regex": `\[TEST\]`, "$options": "i"}},
	}}
	cur, err := db.Collection("clients").Find(ctx, filter)
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	var clients []schema.Client
	if err := cur.All(ctx, &clients); err != nil {
		return err
	}
	var keep bson.ObjectID
	for _, c := range clients {
		if c.Code == "SUNRISE-HSP" {
			keep = c.ID
			break
		}
	}
	if keep.IsZero() && len(clients) > 0 {
		keep = clients[0].ID
	}
	for _, c := range clients {
		fields := bson.M{"name": "Sunrise Multispeciality Hospital", "active": true}
		if c.ID == keep {
			fields["code"] = "SUNRISE-HSP"
		} else {
			fields["code"] = "SUNRISE-HSP-OLD-" + c.ID.Hex()[len(c.ID.Hex())-6:]
			fields["active"] = false
		}
		res, err := db.Collection("clients").UpdateOne(ctx, bson.M{"_id": c.ID}, bson.M{"$set": fields})
		if err != nil {
			return err
		}
		fmt.Printf("clients: %s %q → code=%v (modified %d)\n", c.ID.Hex(), c.Name, fields["code"], res.ModifiedCount)
	}
	return nil
}

func relabelSites(ctx context.Context, db *mongo.Database) error {
	filter := bson.M{"$or": []bson.M{
		{"code": "A"},
		{"code": "MAIN-GL1"},
		{"name": "Site A"},
		{"name": bson.M{"$regex": `\[TEST\].*Site`, "$options": "i"}},
		{"name": bson.M{"$regex": "^Site ", "$options": "i"}},
		{"address": "Demo site"},
	}}
	cur, err := db.Collection("sites").Find(ctx, filter)
	if err != nil {
		return err
	}
	defer cur.Close(ctx)

	type siteDoc struct {
		ID       bson.ObjectID `bson:"_id"`
		ClientID bson.ObjectID `bson:"client_id"`
		Code     string        `bson:"code"`
		Name     string        `bson:"name"`
	}
	var sites []siteDoc
	if err := cur.All(ctx, &sites); err != nil {
		return err
	}

	// Prefer one canonical site per client: keep existing MAIN-GL1 if present, else first match.
	canonical := map[bson.ObjectID]bson.ObjectID{}
	for _, s := range sites {
		if s.Code == "MAIN-GL1" {
			canonical[s.ClientID] = s.ID
		}
	}
	for _, s := range sites {
		if _, ok := canonical[s.ClientID]; !ok {
			canonical[s.ClientID] = s.ID
		}
	}

	modified := 0
	for _, s := range sites {
		keepID := canonical[s.ClientID]
		fields := bson.M{
			"name":     "Sunrise Multispeciality Hospital",
			"address":  "MG Road, Ernakulam",
			"timezone": "Asia/Kolkata",
			"active":   true,
		}
		if s.ID == keepID {
			fields["code"] = "MAIN-GL1"
		} else {
			// Avoid unique (client_id, code) clashes; retire duplicate demo sites.
			fields["code"] = "MAIN-GL1-OLD-" + s.ID.Hex()[len(s.ID.Hex())-6:]
			fields["active"] = false
			fields["name"] = "Sunrise Multispeciality Hospital (retired duplicate)"
		}
		res, err := db.Collection("sites").UpdateOne(ctx, bson.M{"_id": s.ID}, bson.M{"$set": fields})
		if err != nil {
			return err
		}
		modified += int(res.ModifiedCount)
		fmt.Printf("sites: %s %q → code=%v active=%v\n", s.ID.Hex(), s.Name, fields["code"], fields["active"])
	}
	fmt.Printf("sites: updated %d demo site(s)\n", modified)
	return nil
}

func relabelTypes(ctx context.Context, db *mongo.Database) error {
	renames := []struct{ from, to string }{
		{"Scrubber", "Floor scrubber"},
		{"Vacuum", "Wet/dry vacuum"},
		{"Wet vacuum", "Wet/dry vacuum"},
		{"[TEST] Scrubber", "Floor scrubber"},
		{"[TEST] Vacuum", "Wet/dry vacuum"},
		{"[TEST] Wet vacuum", "Wet/dry vacuum"},
	}
	for _, r := range renames {
		res, err := db.Collection("machine_types").UpdateMany(ctx, bson.M{"name": r.from}, bson.M{"$set": bson.M{"name": r.to}})
		if err != nil {
			return err
		}
		if res.MatchedCount > 0 {
			fmt.Printf("machine_types: %q → %q (matched %d modified %d)\n", r.from, r.to, res.MatchedCount, res.ModifiedCount)
		}
	}
	// Strip leftover [TEST] prefixes on type names.
	cur, err := db.Collection("machine_types").Find(ctx, bson.M{"name": bson.M{"$regex": `^\[TEST\]\s*`}})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var typ schema.MachineType
		if err := cur.Decode(&typ); err != nil {
			return err
		}
		clean := strings.TrimSpace(strings.TrimPrefix(typ.Name, "[TEST]"))
		if clean == "" || clean == typ.Name {
			continue
		}
		if _, err := db.Collection("machine_types").UpdateOne(ctx, bson.M{"_id": typ.ID}, bson.M{"$set": bson.M{"name": clean}}); err != nil {
			return err
		}
		fmt.Printf("machine_types: %q → %q\n", typ.Name, clean)
	}
	return cur.Err()
}

func relabelMachines(ctx context.Context, db *mongo.Database) error {
	targets := []struct {
		oldCodes []string
		code     string
		name     string
		kind     string
	}{
		{[]string{"SCB-014", "SC-001", "SCTEST-SC01"}, "SCB-014", "Battery scrubber – ward corridors", "Floor scrubber"},
		{[]string{"VAC-027", "VC-002", "SCTEST-SC02"}, "VAC-027", "Wet/dry vacuum – OT annex", "Wet/dry vacuum"},
	}
	for _, t := range targets {
		var m schema.Machine
		err := db.Collection("machines").FindOne(ctx, bson.M{"asset_code": bson.M{"$in": t.oldCodes}}).Decode(&m)
		if err == mongo.ErrNoDocuments {
			fmt.Printf("machines: no match for %v (skip)\n", t.oldCodes)
			continue
		}
		if err != nil {
			return err
		}
		if m.AssetCode != t.code {
			var clash schema.Machine
			clashErr := db.Collection("machines").FindOne(ctx, bson.M{"asset_code": t.code, "_id": bson.M{"$ne": m.ID}}).Decode(&clash)
			if clashErr == nil {
				fmt.Printf("machines: %s kept; %s already used by another machine\n", m.AssetCode, t.code)
				continue
			}
			if clashErr != mongo.ErrNoDocuments {
				return clashErr
			}
		}
		res, err := db.Collection("machines").UpdateOne(ctx, bson.M{"_id": m.ID}, bson.M{"$set": bson.M{
			"asset_code":   t.code,
			"machine_name": t.name,
			"machine_type": t.kind,
		}})
		if err != nil {
			return err
		}
		fmt.Printf("machines: %s / %q → %s / %q (modified %d)\n", m.AssetCode, m.Name, t.code, t.name, res.ModifiedCount)
	}

	// Any remaining [TEST] machine names: strip prefix only.
	cur, err := db.Collection("machines").Find(ctx, bson.M{"machine_name": bson.M{"$regex": `\[TEST\]`}})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var m schema.Machine
		if err := cur.Decode(&m); err != nil {
			return err
		}
		clean := strings.TrimSpace(strings.ReplaceAll(m.Name, "[TEST]", ""))
		clean = strings.Join(strings.Fields(clean), " ")
		if clean == "" || clean == m.Name {
			continue
		}
		if _, err := db.Collection("machines").UpdateOne(ctx, bson.M{"_id": m.ID}, bson.M{"$set": bson.M{"machine_name": clean}}); err != nil {
			return err
		}
		fmt.Printf("machines: stripped [TEST] from %q → %q\n", m.Name, clean)
	}
	return cur.Err()
}

func relabelDeployments(ctx context.Context, db *mongo.Database) error {
	machineIDs, err := demoMachineIDs(ctx, db)
	if err != nil {
		return err
	}
	cur, err := db.Collection("machine_deployments").Find(ctx, bson.M{"_id": bson.M{"$in": machineIDs}})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	modified := 0
	for cur.Next(ctx) {
		var dep schema.Deployments
		if err := cur.Decode(&dep); err != nil {
			return err
		}
		changed := false
		for i := range dep.Periods {
			if dep.Periods[i].Custody != "Sunrise hospital floor-care team" {
				dep.Periods[i].Custody = "Sunrise hospital floor-care team"
				changed = true
			}
		}
		if !changed {
			continue
		}
		if _, err := db.Collection("machine_deployments").ReplaceOne(ctx, bson.M{"_id": dep.Machine}, dep); err != nil {
			return err
		}
		modified++
	}
	if err := cur.Err(); err != nil {
		return err
	}
	fmt.Printf("deployments: updated %d → Sunrise hospital floor-care team\n", modified)
	return nil
}

func relabelRates(ctx context.Context, db *mongo.Database) error {
	cur, err := db.Collection("client_machine_rates").Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	modified := 0
	for cur.Next(ctx) {
		var rate schema.RateCard
		if err := cur.Decode(&rate); err != nil {
			return err
		}
		changed := false
		for i := range rate.Versions {
			if rate.Versions[i].Agreement == "Demo agreement" || strings.Contains(strings.ToLower(rate.Versions[i].Agreement), "demo") {
				rate.Versions[i].Agreement = "Annual machine hire FY26-27"
				changed = true
			}
		}
		if !changed {
			continue
		}
		if _, err := db.Collection("client_machine_rates").ReplaceOne(ctx, bson.M{"_id": rate.ID}, rate); err != nil {
			return err
		}
		modified++
	}
	if err := cur.Err(); err != nil {
		return err
	}
	fmt.Printf("rates: updated %d → Annual machine hire FY26-27\n", modified)
	return nil
}

func demoMachineIDs(ctx context.Context, db *mongo.Database) ([]bson.ObjectID, error) {
	cur, err := db.Collection("machines").Find(ctx, bson.M{"asset_code": bson.M{"$in": []string{"SCB-014", "VAC-027", "SC-001", "VC-002", "SCTEST-SC01", "SCTEST-SC02"}}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var ids []bson.ObjectID
	for cur.Next(ctx) {
		var m schema.Machine
		if err := cur.Decode(&m); err != nil {
			return nil, err
		}
		ids = append(ids, m.ID)
	}
	return ids, cur.Err()
}
