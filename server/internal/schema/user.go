package schema

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           bson.ObjectID `bson:"_id" alias:"user_id"`
	Name         string        `bson:"name"`
	Email        string        `bson:"email"`
	PhoneNumber  *string       `bson:"phone_number,omitempty"`
	PasswordHash *string       `bson:"password_hash,omitempty" password:"password" json:"-"`
	RoleID       *string       `bson:"role,omitempty" ref:"roles.role_name"`
}

func hashPassword(raw json.RawMessage) (string, error) {
	var password string
	if json.Unmarshal(raw, &password) != nil || strings.TrimSpace(password) == "" {
		return "", fmt.Errorf("password must be a nonblank string")
	}
	if len(password) > 72 {
		return "", fmt.Errorf("password exceeds the 72-byte limit")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}
