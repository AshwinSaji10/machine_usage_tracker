package store

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"time"

	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// Provision only on explicit local invocation. Re-running setup never changes
// an existing user's password or grants an existing account new permissions.
func (s *Store) SetupOperator(ctx context.Context, email, name, password string) ([]string, error) {
	email = normalizeEmail(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("provide an email address and a display name")
	}
	if strings.TrimSpace(password) == "" || len(password) > 72 {
		return nil, fmt.Errorf("provide a nonblank password of at most 72 bytes")
	}
	permissions := s.db.Collection("permissions")
	var permission schema.Permission
	upsert := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	err = permissions.FindOneAndUpdate(ctx, bson.M{"code": OperatePermission}, bson.M{"$setOnInsert": bson.M{"permission_name": "Operate machines"}}, upsert).Decode(&permission)
	if err != nil {
		return nil, err
	}
	// A reserved ID keeps setup repeatable when the display name is renamed.
	roleID := bson.ObjectID{0x48, 0x4d, 0x58, 0x4f, 0x50, 0x52, 0, 0, 0, 0, 0, 1}
	var role schema.Role
	err = s.db.Collection("roles").FindOneAndUpdate(ctx, bson.M{"_id": roleID}, bson.M{"$setOnInsert": bson.M{"role_name": "Machine Operator / Janitor", "permissions": []string{permission.ID.Hex()}}}, upsert).Decode(&role)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(role.PermissionIDs, permission.ID.Hex()) {
		return nil, fmt.Errorf("the provisioned operator role no longer grants machine operation")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	var user schema.User
	err = s.db.Collection("users").FindOneAndUpdate(ctx, bson.M{"email": email}, bson.M{"$setOnInsert": bson.M{"name": strings.TrimSpace(name), "password_hash": string(hash), "role": roleID.Hex()}}, upsert).Decode(&user)
	if err != nil {
		return nil, err
	}
	identity, err := s.identity(ctx, user)
	if err != nil {
		return nil, err
	}
	if user.PasswordHash == nil || !slices.Contains(identity.Permissions, OperatePermission) {
		return nil, errors.New("existing account preserved; choose a new operator email or administer the existing account locally")
	}
	codes := []string{}
	for _, m := range []struct{ code, name, kind string }{
		{"SCB-014", "Battery scrubber – ward corridors", "Floor scrubber"},
		{"VAC-027", "Wet/dry vacuum – OT annex", "Wet/dry vacuum"},
	} {
		_, err := s.db.Collection("machines").UpdateOne(ctx, bson.M{"asset_code": m.code}, bson.M{"$setOnInsert": bson.M{"machine_name": m.name, "machine_type": m.kind, "purchase_date": "2026-11-20"}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return nil, err
		}
		codes = append(codes, m.code)
	}
	if err := s.setupSampleSite(ctx, user, role.ID, codes); err != nil {
		return nil, err
	}
	return codes, nil
}

func (s *Store) setupSampleSite(ctx context.Context, u schema.User, role bson.ObjectID, codes []string) error {
	client, err := s.seedRecord(ctx, "clients", bson.M{"code": "SUNRISE-HSP"}, bson.M{"name": "Sunrise Multispeciality Hospital", "active": true})
	if err != nil {
		return err
	}
	site, err := s.seedRecord(ctx, "sites", bson.M{"code": "MAIN-GL1", "client_id": client}, bson.M{"name": "Main Block – Ground and Level 1", "address": "MG Road, Ernakulam", "timezone": "Asia/Kolkata", "active": true})
	if err != nil {
		return err
	}
	if u.RoleID == nil || *u.RoleID != role.Hex() {
		return fmt.Errorf("choose an account with the demo operator role for sample site setup")
	}
	_, err = s.seedRecord(ctx, "role_assignments", bson.M{"user_id": u.ID, "role_id": role, "scope": "site", "scope_id": site}, bson.M{})
	if err != nil {
		return err
	}
	for _, code := range codes {
		var m schema.Machine
		if err = s.db.Collection("machines").FindOne(ctx, bson.M{"asset_code": code}).Decode(&m); err != nil {
			return err
		}
		typeID := m.TypeID
		if typeID.IsZero() {
			typeID, err = s.seedRecord(ctx, "machine_types", bson.M{"name": m.Type}, bson.M{"max_run_minutes": int64(720), "service_interval_hours": int64(200)})
			if err != nil {
				return err
			}
			_, err = s.db.Collection("machines").UpdateOne(ctx, bson.M{"_id": m.ID, "machine_type_id": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"machine_type_id": typeID}})
			if err != nil {
				return err
			}
		}
		from := time.Now().UTC().Truncate(time.Second)
		_, err = s.seedRecord(ctx, "machine_deployments", bson.M{"_id": m.ID}, bson.M{"periods": []schema.Placement{{ID: bson.NewObjectID(), From: from, Site: site, Custody: "Floor care team – Main Block"}}})
		if err != nil {
			return err
		}
		hourly, _ := bson.ParseDecimal128("600.00")
		_, err = s.seedRecord(ctx, "client_machine_rates", bson.M{"client_id": client, "machine_type_id": typeID}, bson.M{"currency": "INR", "versions": []schema.Rate{{ID: bson.NewObjectID(), From: from, Hourly: hourly, Agreement: "Annual machine hire FY26-27"}}})
		if err != nil {
			return err
		}
	}
	return nil
}
