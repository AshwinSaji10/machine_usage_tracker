package store

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"collectionmanager/internal/pricing"
	"collectionmanager/internal/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

const kimsName = "KIMS Multispeciality Hospital"

type HospitalDemoFiles struct {
	Backup      string
	Credentials string
}

type demoHospital struct {
	client, site         bson.ObjectID
	operator, supervisor bson.ObjectID
}

// SetupHospitals provisions the two-hospital fixtures in an explicitly chosen
// local demo database. Existing passwords and grants are kept.
func (s *Store) SetupHospitals(ctx context.Context, outputDir string) (HospitalDemoFiles, error) {
	var files HospitalDemoFiles
	sunrise, err := s.demoHospital(ctx, sunriseName, "SUNRISE-HSP", "MAIN-GL1", "MG Road, Ernakulam")
	if err != nil {
		return files, err
	}
	files.Backup, err = s.consolidateSunrise(ctx, sunrise.client, sunrise.site, outputDir)
	if err != nil {
		return files, err
	}
	kims, err := s.demoHospital(ctx, kimsName, "KIMS-HSP", "KIMS-KOC", "Ernakulam, Kerala")
	if err != nil {
		return files, err
	}
	files.Credentials, err = s.demoAccounts(ctx, &sunrise, &kims, outputDir)
	if err != nil {
		return files, err
	}

	from := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	assets := []struct {
		hospital                               demoHospital
		code, name, kind, model, rate, oldName string
	}{
		{sunrise, "SCB-014", "Battery scrubber", "Floor scrubber", "BD 50/50 C Bp Classic", "600.00", "Battery scrubber – ward corridors"},
		{sunrise, "VAC-027", "Wet/dry vacuum", "Wet/dry vacuum", "NT 30/1 Tact Te L", "480.00", "Wet/dry vacuum – OT annex"},
		{sunrise, "VAC-031", "Wet/dry vacuum", "Wet/dry vacuum", "NT 30/1 Tact Te L", "480.00", "Wet/dry vacuum – outpatient clinics"},
		{kims, "SCB-042", "Battery scrubber – facilities team", "Floor scrubber", "BD 50/50 C Bp Classic", "650.00", ""},
		{kims, "VAC-048", "Wet/dry vacuum – facilities team", "Wet/dry vacuum", "NT 30/1 Tact Te L", "500.00", ""},
	}
	for _, asset := range assets {
		if err := s.demoAsset(ctx, asset.hospital, from, asset.code, asset.name, asset.kind, asset.model, asset.rate); err != nil {
			return files, err
		}
		if asset.oldName != "" {
			_, err := s.db.Collection("machines").UpdateOne(ctx,
				bson.M{"asset_code": asset.code, "machine_name": asset.oldName},
				bson.M{"$set": bson.M{"machine_name": asset.name}},
			)
			if err != nil {
				return files, err
			}
		}
	}
	for _, fixture := range []struct {
		hospital demoHospital
		code     string
		number   int
	}{{sunrise, "SCB-014", 1}, {kims, "SCB-042", 2}} {
		if err := s.demoUsage(ctx, fixture.hospital, fixture.code, fixture.number); err != nil {
			return files, err
		}
	}
	return files, nil
}

func (s *Store) demoHospital(ctx context.Context, name, clientCode, siteCode, address string) (demoHospital, error) {
	var h demoHospital
	var err error
	h.client, err = s.seedRecord(ctx, "clients", bson.M{"code": clientCode}, bson.M{"name": name, "active": true})
	if err != nil {
		return h, err
	}
	h.site, err = s.seedRecord(ctx, "sites", bson.M{"client_id": h.client, "code": siteCode}, bson.M{"name": name, "address": address, "timezone": "Asia/Kolkata", "active": true})
	return h, err
}

func (s *Store) demoAccounts(ctx context.Context, sunrise, kims *demoHospital, outputDir string) (string, error) {
	type account struct {
		name, email, permission string
		hospital                *demoHospital
		id                      bson.ObjectID
		password                string
	}
	accounts := []account{
		{name: "Anjali Nair", email: "sunrise.operator@example.test", permission: OperatePermission, hospital: sunrise},
		{name: "Vivek Menon", email: "sunrise.supervisor@example.test", permission: ReviewPermission, hospital: sunrise},
		{name: "Meera Joseph", email: "kims.operator@example.test", permission: OperatePermission, hospital: kims},
		{name: "Arun Thomas", email: "kims.supervisor@example.test", permission: ReviewPermission, hospital: kims},
		{name: "Lakshmi Pillai", email: "billing.admin@example.test", permission: BillingPermission},
		{name: "Suresh Kumar", email: "sunrise.technician@example.test", permission: ServicePermission, hospital: sunrise},
		{name: "Nikhil Varghese", email: "kims.technician@example.test", permission: ServicePermission, hospital: kims},
	}
	var credentials strings.Builder
	for i := range accounts {
		a := &accounts[i]
		a.id = bson.ObjectID{0x48, 0x4d, 0x58, 0x44, 0x45, 0x4d, 0x4f, 1, 0, 0, 0, byte(i + 1)}
		var existing schema.User
		err := s.db.Collection("users").FindOne(ctx, bson.M{"$or": bson.A{bson.M{"_id": a.id}, bson.M{"email": a.email}}}).Decode(&existing)
		if errors.Is(err, mongo.ErrNoDocuments) {
			secret := make([]byte, 18)
			if _, err := rand.Read(secret); err != nil {
				return "", err
			}
			a.password = base64.RawURLEncoding.EncodeToString(secret)
			fmt.Fprintln(&credentials, a.email, a.password)
		} else if err != nil {
			return "", err
		} else if existing.ID != a.id || existing.Email != a.email || existing.PasswordHash == nil {
			return "", bad("demo login conflicts with an existing account: " + a.email)
		}
	}
	var path string
	if credentials.Len() > 0 {
		var err error
		path, err = writeDemoFile(outputDir, "hospital-demo-logins-*.txt", []byte(credentials.String()))
		if err != nil {
			return path, err
		}
	}
	roleNames := map[string]string{OperatePermission: "Hospital Demo Operator", ReviewPermission: "Hospital Demo Supervisor", BillingPermission: "Hospital Demo Billing Admin", ServicePermission: "Hospital Demo Technician"}
	for _, a := range accounts {
		roleID := bson.ObjectID{0x48, 0x4d, 0x58, 0x44, 0x45, 0x4d, 0x4f, 2}
		for i, permission := range []string{OperatePermission, ReviewPermission, BillingPermission, ServicePermission} {
			if a.permission == permission {
				roleID[11] = byte(i + 1)
				break
			}
		}
		var permission schema.Permission
		if err := s.db.Collection("permissions").FindOne(ctx, bson.M{"code": a.permission}).Decode(&permission); err != nil {
			return path, err
		}
		if _, err := s.seedRecord(ctx, "roles", bson.M{"_id": roleID}, bson.M{"role_name": roleNames[a.permission], "permissions": []string{permission.ID.Hex()}}); err != nil {
			return path, err
		}
		codes, err := s.roleCodes(ctx, roleID)
		if err != nil {
			return path, err
		}
		if len(codes) != 1 || codes[0] != a.permission {
			return path, bad("demo role permissions have changed")
		}
		if a.password != "" {
			hash, err := bcrypt.GenerateFromPassword([]byte(a.password), bcrypt.DefaultCost)
			if err != nil {
				return path, err
			}
			if _, err := s.db.Collection("users").InsertOne(ctx, bson.M{"_id": a.id, "email": a.email, "name": a.name, "password_hash": string(hash)}); err != nil {
				return path, err
			}
		}
		assignment := bson.M{"user_id": a.id, "role_id": roleID, "scope": "company", "scope_id": bson.M{"$exists": false}}
		if a.hospital != nil {
			assignment["scope"], assignment["scope_id"] = "site", a.hospital.site
			if a.permission == OperatePermission {
				a.hospital.operator = a.id
			} else if a.permission == ReviewPermission {
				a.hospital.supervisor = a.id
			}
		}
		if _, err := s.seedRecord(ctx, "role_assignments", assignment, bson.M{}); err != nil {
			return path, err
		}
	}
	return path, nil
}

func (s *Store) demoAsset(ctx context.Context, h demoHospital, from time.Time, code, name, kind, model, rate string) error {
	typ, err := s.seedRecord(ctx, "machine_types", bson.M{"name": kind}, bson.M{"service_interval_hours": int64(200), "max_run_minutes": int64(120)})
	if err != nil {
		return err
	}
	id, err := s.seedRecord(ctx, "machines", bson.M{"asset_code": code}, bson.M{
		"machine_name": name, "machine_type_id": typ, "purchase_date": "2026-11-20",
		"make": "Kärcher", "model": model, "serial_number": "KAR-260-" + code,
	})
	if err != nil {
		return err
	}
	if _, err := s.seedRecord(ctx, "machine_deployments", bson.M{"_id": id}, bson.M{"periods": []schema.Placement{{ID: bson.NewObjectID(), From: from, Site: h.site, Custody: "Hospital floor-care team"}}}); err != nil {
		return err
	}
	hourly, err := bson.ParseDecimal128(rate)
	if err != nil {
		return err
	}
	_, err = s.seedRecord(ctx, "client_machine_rates", bson.M{"client_id": h.client, "machine_type_id": typ}, bson.M{"currency": "INR", "versions": []schema.Rate{{ID: bson.NewObjectID(), From: from, Hourly: hourly, Agreement: "Hospital equipment hire FY 2026–27"}}})
	return err
}

func (s *Store) demoUsage(ctx context.Context, h demoHospital, code string, number int) error {
	var machine schema.Machine
	if err := s.db.Collection("machines").FindOne(ctx, bson.M{"asset_code": code}).Decode(&machine); err != nil {
		return err
	}
	for i := range 2 {
		id := fmt.Sprintf("d3b00000-0000-4000-8000-%012d", number*10+i)
		err := s.db.Collection("machine_sessions").FindOne(ctx, bson.M{"_id": id}).Err()
		if err == nil {
			continue
		}
		if !errors.Is(err, mongo.ErrNoDocuments) {
			return err
		}
		start := time.Date(2026, 11, 29, 4+i*2, 15, 0, 0, time.UTC)
		a, err := s.allocation(ctx, machine.ID, start)
		if errors.Is(err, mongo.ErrNoDocuments) {
			// An existing demo machine may have first been deployed after the fixture date.
			current, placementErr := s.currentPlacement(ctx, machine.ID, time.Now())
			if placementErr != nil {
				return placementErr
			}
			start = current.From.Add(time.Duration(i*2) * time.Hour).UTC().Truncate(time.Second)
			a, err = s.allocation(ctx, machine.ID, start)
		}
		if err != nil {
			return err
		}
		if a.Site.ID != h.site || a.Client.ID != h.client {
			return bad("unexpected demo deployment for " + code)
		}
		stop := start.Add(time.Duration(38+i*11) * time.Minute)
		if !stop.Before(time.Now()) {
			continue
		}
		stopEvent := fmt.Sprintf("d3b00000-0000-4000-9000-%012d", number*10+i)
		r := schema.Session{ID: id, Machine: machine.ID, MachineName: machine.Name, Asset: code, Type: machine.TypeID, Operator: h.operator,
			Site: h.site, SiteName: a.Site.Name, Client: h.client, ClientName: a.Client.Name, Deployment: a.Placement.ID,
			Start: start, Stop: &stop, Received: start, StopReceived: &stop, DeviceStop: &stop, StopEvent: stopEvent, Status: "pending", Revision: 2,
			Flags: []string{}, Audit: []schema.Audit{{Action: "start", Actor: h.operator, At: start}, {Action: "stop", Actor: h.operator, At: stop}}}
		overlap, err := s.overlap(ctx, r, &stop, false)
		if err != nil {
			return err
		}
		if overlap {
			return bad("demo usage would overlap existing usage for " + code)
		}
		var card schema.RateCard
		if err := s.db.Collection("client_machine_rates").FindOne(ctx, bson.M{"client_id": h.client, "machine_type_id": machine.TypeID}).Decode(&card); err != nil {
			return err
		}
		if err := pricing.Apply(&r, stop, card); err != nil {
			return err
		}
		if !r.Priced {
			return bad("demo rate does not cover " + code)
		}
		if i == 0 {
			r.Status = "approved"
			r.Revision++
			r.Audit = append(r.Audit, schema.Audit{Action: "approve", Actor: h.supervisor, At: stop.Add(time.Minute), Reason: "Verified against the hospital floor-care shift log."})
		}
		if _, err := s.db.Collection("machine_sessions").InsertOne(ctx, r); err != nil {
			return err
		}
	}
	return nil
}
