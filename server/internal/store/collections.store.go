package store

import (
	"context"
	"encoding/json"
	"fmt"

	"collectionmanager/internal/schema"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Records struct {
	store      *Store
	Definition schema.Model
	collection *mongo.Collection
	ctx        context.Context
}

func (s *Store) Records(ctx context.Context, name string) (Records, error) {
	if !schema.ValidName(name) {
		return Records{}, ErrInvalidName
	}
	model, ok := schema.Lookup(name)
	if !ok {
		return Records{}, ErrCollectionMissing
	}
	return Records{store: s, Definition: model, collection: s.db.Collection(name), ctx: ctx}, nil
}

func (r Records) List() ([]bson.M, error) {
	cursor, err := r.collection.Find(r.ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(r.ctx)
	docs := []bson.M{}
	for cursor.Next(r.ctx) {
		record := r.Definition.NewRecord()
		if err := cursor.Decode(record); err != nil {
			return nil, err
		}
		docs = append(docs, r.Definition.Document(record))
	}
	return docs, cursor.Err()
}

func (r Records) Get(id bson.ObjectID) (bson.M, error) {
	record := r.Definition.NewRecord()
	if err := r.collection.FindOne(r.ctx, bson.M{"_id": id}).Decode(record); err != nil {
		return nil, err
	}
	return r.Definition.Document(record), nil
}

func (r Records) Insert(input map[string]json.RawMessage) (bson.M, error) {
	return r.save(input, bson.NewObjectID(), false)
}

func (r Records) Replace(id bson.ObjectID, input map[string]json.RawMessage) (bson.M, error) {
	return r.save(input, id, true)
}

func (r Records) Delete(id bson.ObjectID) error {
	r.store.writes.Lock()
	defer r.store.writes.Unlock()
	for _, c := range schema.Collections() {
		for _, f := range c.Fields {
			if f.Target != r.Definition.Name {
				continue
			}
			count, err := r.store.db.Collection(c.Name).CountDocuments(r.ctx, bson.M{f.Name: id.Hex()}, options.Count().SetLimit(1))
			if err != nil {
				return err
			}
			if count > 0 {
				return fmt.Errorf("%w by %s.%s", ErrRecordInUse, c.Name, f.Name)
			}
		}
	}
	res, err := r.collection.DeleteOne(r.ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrRecordMissing
	}
	return nil
}

func (r Records) validateReferences(doc bson.M) error {
	for _, f := range r.Definition.Fields {
		value, present := doc[f.Name]
		if f.Target == "" || !present {
			continue
		}
		var values []string
		if f.Type == "references" {
			values = value.([]string)
		} else {
			values = []string{value.(string)}
		}
		ids := make([]bson.ObjectID, 0, len(values))
		for _, value := range values {
			id, err := bson.ObjectIDFromHex(value)
			if err != nil {
				return fmt.Errorf("%w: invalid ID for %q", ErrInvalidRecord, f.Name)
			}
			ids = append(ids, id)
		}
		count, err := r.store.db.Collection(f.Target).CountDocuments(r.ctx, bson.M{"_id": bson.M{"$in": ids}})
		if err != nil {
			return err
		}
		if count != int64(len(ids)) {
			return fmt.Errorf("%w: select existing records from %s for %q", ErrInvalidRecord, f.Target, f.Name)
		}
	}
	return nil
}

func (r Records) save(input map[string]json.RawMessage, id bson.ObjectID, replace bool) (bson.M, error) {
	record, err := r.Definition.Decode(input, id, !replace)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRecord, err)
	}
	doc := r.Definition.Document(record)
	r.store.writes.Lock()
	defer r.store.writes.Unlock()
	if err := r.validateReferences(doc); err != nil {
		return nil, err
	}
	if replace {
		result, err := r.replace(id, record)
		if err != nil {
			return nil, err
		}
		if result.MatchedCount == 0 {
			return nil, ErrRecordMissing
		}
	} else if _, err := r.collection.InsertOne(r.ctx, record); err != nil {
		return nil, err
	}
	return doc, nil
}

func (r Records) replace(id bson.ObjectID, record any) (*mongo.UpdateResult, error) {
	filter := bson.M{"_id": id}
	if user, ok := record.(*schema.User); ok && user.PasswordHash == nil {
		// Preserve the current hash in the same write that replaces the public fields.
		// A legacy user without a hash keeps that field absent.
		update := mongo.Pipeline{{{Key: "$replaceWith", Value: bson.M{"$mergeObjects": bson.A{
			bson.M{"$literal": user}, bson.M{"password_hash": "$password_hash"},
		}}}}}
		return r.collection.UpdateOne(r.ctx, filter, update)
	}
	return r.collection.ReplaceOne(r.ctx, filter, record)
}
