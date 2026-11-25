package schema

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Model derives form metadata and MongoDB validators from the same type used for CRUD.
type Model struct {
	Collection
	recordType   reflect.Type
	idIndex      int
	fieldIndexes []int
}

func describe[T any](name string) Model {
	t := reflect.TypeFor[T]()
	m := Model{Collection: Collection{Name: name}, recordType: t, idIndex: -1}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		key, option, _ := strings.Cut(sf.Tag.Get("bson"), ",")
		if key == "_id" {
			if sf.Type != reflect.TypeFor[bson.ObjectID]() || m.idIndex >= 0 {
				panic(t.Name() + ": expected a single ObjectID")
			}
			m.idIndex, m.IDField = i, sf.Tag.Get("alias")
			continue
		}
		ft := sf.Type
		f := Field{Name: key, Required: option != "omitempty"}
		if !f.Required {
			if ft.Kind() != reflect.Pointer {
				panic(t.Name() + "." + sf.Name + ": use a pointer to distinguish an omitted value")
			}
			ft = ft.Elem()
		}
		switch ft {
		case reflect.TypeFor[string]():
			f.Type = "text"
		case reflect.TypeFor[float64]():
			f.Type = "number"
		case reflect.TypeFor[bool]():
			f.Type = "boolean"
		}
		if inputName := sf.Tag.Get("password"); inputName != "" {
			f.Name, f.StoredAs = inputName, key
			f.Type, f.RequiredOnCreate = "password", true
		}
		if target := sf.Tag.Get("ref"); target != "" {
			f.Target, f.LabelField, _ = strings.Cut(target, ".")
			switch ft {
			case reflect.TypeFor[string]():
				f.Type = "reference"
			case reflect.TypeFor[[]string]():
				f.Type = "references"
			default:
				panic(t.Name() + "." + sf.Name + ": invalid reference type")
			}
		}
		m.Fields = append(m.Fields, f)
		m.fieldIndexes = append(m.fieldIndexes, i)
	}
	if m.idIndex < 0 {
		panic(t.Name() + ": missing _id field")
	}
	if err := m.Validate(); err != nil {
		panic(err)
	}
	return m
}

func (m Model) NewRecord() any {
	return reflect.New(m.recordType).Interface()
}

// Decode accepts exactly the writable wire names. Generated IDs are supplied by the server.
func (m Model) Decode(input map[string]json.RawMessage, id bson.ObjectID, creating bool) (any, error) {
	if input == nil {
		return nil, fmt.Errorf("expected a JSON object")
	}
	for key := range input {
		if !m.hasField(key) {
			return nil, fmt.Errorf("unknown field %q", key)
		}
	}
	record := m.NewRecord()
	v := reflect.ValueOf(record).Elem()
	v.Field(m.idIndex).Set(reflect.ValueOf(id))
	for i, f := range m.Fields {
		raw, ok := input[f.Name]
		if !ok {
			if f.Required || (creating && f.RequiredOnCreate) {
				return nil, fmt.Errorf("field %q is required", f.Name)
			}
			continue
		}
		dest := v.Field(m.fieldIndexes[i])
		if f.Type == "password" {
			hash, err := hashPassword(raw)
			if err != nil {
				return nil, err
			}
			dest.Set(reflect.ValueOf(&hash))
			continue
		}
		if string(raw) == "null" || json.Unmarshal(raw, dest.Addr().Interface()) != nil {
			return nil, fmt.Errorf("field %q expects %s", f.Name, f.Type)
		}
		if err := f.validateValue(reflect.Indirect(dest).Interface()); err != nil {
			return nil, err
		}
	}
	return record, nil
}

func (m Model) hasField(name string) bool {
	for _, f := range m.Fields {
		if f.Name == name {
			return true
		}
	}
	return false
}

// Document projects a typed record onto the public API, including the generated ID alias.
func (m Model) Document(record any) bson.M {
	v := reflect.ValueOf(record).Elem()
	id := v.Field(m.idIndex).Interface()
	doc := bson.M{"_id": id}
	if m.IDField != "" {
		doc[m.IDField] = id
	}
	for i, f := range m.Fields {
		if f.Type == "password" {
			continue
		}
		value := reflect.Indirect(v.Field(m.fieldIndexes[i]))
		if value.IsValid() {
			doc[f.Name] = value.Interface()
		}
	}
	return doc
}
