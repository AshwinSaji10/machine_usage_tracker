package main

import (
	"context"
	"fmt"
	"os"
	"regexp"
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
	assetPattern := regexp.MustCompile(`^(SCTEST|SCB-|VAC-|SC-|VC-)`)
	cur, err := db.Collection("machines").Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)

	var operator schema.User
	if err := db.Collection("users").FindOne(ctx, bson.M{}).Decode(&operator); err != nil {
		return fmt.Errorf("no users found: %w", err)
	}

	seeded := 0
	for cur.Next(ctx) {
		var m schema.Machine
		if err := cur.Decode(&m); err != nil {
			return err
		}
		if !assetPattern.MatchString(m.AssetCode) && !regexp.MustCompile(`\[TEST\]`).MatchString(m.Name) {
			continue
		}
		if m.TypeID.IsZero() {
			fmt.Println("skip", m.AssetCode, ": missing machine_type_id")
			continue
		}

		var typ schema.MachineType
		if err := db.Collection("machine_types").FindOne(ctx, bson.M{"_id": m.TypeID}).Decode(&typ); err != nil {
			return err
		}
		intervalH := typ.ServiceHours
		if intervalH <= 0 {
			intervalH = 1
		}
		runMinutes := intervalH*60 + 15
		if runMinutes < 75 {
			runMinutes = 75
		}

		var dep schema.Deployments
		if err := db.Collection("machine_deployments").FindOne(ctx, bson.M{"_id": m.ID}).Decode(&dep); err != nil || len(dep.Periods) == 0 {
			fmt.Println("skip", m.AssetCode, ": missing deployment")
			continue
		}
		period := dep.Periods[len(dep.Periods)-1]
		if period.Site.IsZero() {
			fmt.Println("skip", m.AssetCode, ": warehouse placement not supported by seed")
			continue
		}
		var site schema.Site
		if err := db.Collection("sites").FindOne(ctx, bson.M{"_id": period.Site}).Decode(&site); err != nil {
			return err
		}
		var client schema.Client
		if err := db.Collection("clients").FindOne(ctx, bson.M{"_id": site.ClientID}).Decode(&client); err != nil {
			return err
		}

		var last schema.Service
		start := time.Now().UTC().Add(-time.Duration(runMinutes) * time.Minute)
		err = db.Collection("maintenance_services").FindOne(ctx, bson.M{"machine_id": m.ID}, options.FindOne().SetSort(bson.D{{Key: "serviced_at", Value: -1}})).Decode(&last)
		if err == nil {
			start = last.At.Add(time.Minute)
		} else if err != mongo.ErrNoDocuments {
			return err
		}
		stop := start.Add(time.Duration(runMinutes) * time.Minute)
		sessionID := fmt.Sprintf("seed-due-%s-%d", m.AssetCode, start.Unix())

		var existing schema.Session
		if err := db.Collection("machine_sessions").FindOne(ctx, bson.M{"_id": sessionID}).Decode(&existing); err == nil {
			fmt.Println("exists", sessionID)
			continue
		} else if err != mongo.ErrNoDocuments {
			return err
		}

		stopCopy := stop
		received := stop
		session := schema.Session{
			ID:           sessionID,
			Machine:      m.ID,
			MachineName:  m.Name,
			Asset:        m.AssetCode,
			Operator:     operator.ID,
			Site:         site.ID,
			SiteName:     site.Name,
			Client:       client.ID,
			ClientName:   client.Name,
			Type:         m.TypeID,
			Deployment:   period.ID,
			Start:        start,
			Stop:         &stopCopy,
			Received:     start,
			StopReceived: &received,
			StopEvent:    sessionID + "-stop",
			Exclusive:    false,
			Status:       "approved",
			Flags:        []string{},
			Charges:      []schema.Charge{},
			Currency:     "INR",
			Priced:       false,
			Audit: []schema.Audit{
				{Action: "start", Actor: operator.ID, At: start, Reason: "seed due demo session"},
				{Action: "stop", Actor: operator.ID, At: stop, Reason: "seed due demo session"},
			},
			Revision: 1,
		}
		if _, err := db.Collection("machine_sessions").InsertOne(ctx, session); err != nil {
			return err
		}
		seeded++
		fmt.Printf("seeded %s run %dm (interval %dh) %s\n", m.AssetCode, runMinutes, intervalH, sessionID)
	}
	if err := cur.Err(); err != nil {
		return err
	}
	fmt.Printf("done. seeded %d session(s)\n", seeded)
	return nil
}
