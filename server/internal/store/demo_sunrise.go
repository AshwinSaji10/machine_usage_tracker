package store

import (
	"context"
	"errors"
	"os"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const sunriseName = "Sunrise Multispeciality Hospital"

// Consolidate known local demo records. Issued statement snapshots retain their
// original display labels. The backup holds the original mutable records only.
func (s *Store) consolidateSunrise(ctx context.Context, client, site bson.ObjectID, outputDir string) (string, error) {
	sites := s.db.Collection("sites")
	var east struct {
		ID bson.ObjectID `bson:"_id"`
	}
	err := sites.FindOne(ctx, bson.M{"client_id": client, "code": "EAST-OPD", "active": false}).Decode(&east)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return "", err
	}
	type target struct {
		name   string
		filter bson.M
		update bson.M
	}
	siteIDs := bson.A{site}
	if !east.ID.IsZero() {
		siteIDs = append(siteIDs, east.ID)
	}
	targets := []target{
		{"sites", bson.M{"_id": site, "name": bson.M{"$ne": sunriseName}}, bson.M{"$set": bson.M{"name": sunriseName}}},
		{"machine_sessions", bson.M{"client_id": client, "site_id": bson.M{"$in": siteIDs}, "$or": bson.A{bson.M{"site_id": bson.M{"$ne": site}}, bson.M{"site_name": bson.M{"$ne": sunriseName}}}}, bson.M{"$set": bson.M{"site_id": site, "site_name": sunriseName}, "$inc": bson.M{"revision": int64(1)}}},
	}
	if !east.ID.IsZero() {
		n, err := s.db.Collection("machine_sessions").CountDocuments(ctx, bson.M{"site_id": east.ID, "client_id": bson.M{"$ne": client}})
		if err != nil {
			return "", err
		}
		if n != 0 {
			return "", bad("East Wing has sessions for another client")
		}
		targets = append(targets,
			target{"machine_deployments", bson.M{"periods.site_id": east.ID}, bson.M{"$set": bson.M{"periods.$[east].site_id": site, "periods.$[east].custody": "Sunrise hospital floor-care team"}}},
			target{"sites", bson.M{"_id": east.ID}, bson.M{"$set": bson.M{"code": "EAST-OPD-ARCHIVED", "active": false}}},
		)
	}
	backup := bson.M{}
	for _, t := range targets {
		rows, err := s.db.Collection(t.name).Find(ctx, t.filter)
		if err != nil {
			return "", err
		}
		var docs []bson.Raw
		if err := rows.All(ctx, &docs); err != nil {
			return "", err
		}
		for _, doc := range docs {
			key := t.name + "/" + doc.Lookup("_id").String()
			backup[key] = doc
		}
	}
	if len(backup) == 0 {
		return "", nil
	}
	active, err := s.db.Collection("machine_sessions").CountDocuments(ctx, bson.M{"site_id": bson.M{"$in": siteIDs}, "status": "running"})
	if err != nil {
		return "", err
	}
	if active != 0 {
		return "", bad("stop active Sunrise sessions before demo site consolidation")
	}
	data, err := bson.MarshalExtJSON(bson.M{"database": s.db.Name(), "documents": backup}, true, false)
	if err != nil {
		return "", err
	}
	path, err := writeDemoFile(outputDir, "sunrise-before-consolidation-*.json", data)
	if err != nil {
		return "", err
	}
	for _, t := range targets {
		coll := s.db.Collection(t.name)
		if t.name == "machine_deployments" {
			_, err = coll.UpdateMany(ctx, t.filter, t.update, options.UpdateMany().SetArrayFilters([]any{bson.M{"east.site_id": east.ID}}))
		} else {
			_, err = coll.UpdateMany(ctx, t.filter, t.update)
		}
		if err != nil {
			return path, err
		}
	}
	return path, nil
}

func writeDemoFile(dir, pattern string, data []byte) (string, error) {
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return f.Name(), err
	}
	return f.Name(), f.Sync()
}
