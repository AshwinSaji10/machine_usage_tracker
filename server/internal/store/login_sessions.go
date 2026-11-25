package store

import (
	"collectionmanager/internal/schema"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
	"time"
)

func tokenKey(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func (s *Store) Login(ctx context.Context, email, password string) (Identity, string, error) {
	var user schema.User
	err := s.db.Collection("users").FindOne(ctx, bson.M{"email": normalizeEmail(email)}).Decode(&user)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return Identity{}, "", err
	}
	if user.PasswordHash == nil || len(password) > 72 || bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)) != nil {
		return Identity{}, "", ErrUnauthenticated
	}
	id, err := s.identity(ctx, user)
	if err != nil {
		return Identity{}, "", err
	}
	token := rand.Text()
	id.ExpiresAt = time.Now().UTC().Add(LoginLifetime)
	_, err = s.db.Collection("login_sessions").InsertOne(ctx, bson.M{"_id": tokenKey(token), "user_id": user.ID, "expires_at": id.ExpiresAt})
	return id, token, err
}

func (s *Store) CurrentUser(ctx context.Context, token string) (Identity, error) {
	var session struct {
		Expires time.Time     `bson:"expires_at"`
		UserID  bson.ObjectID `bson:"user_id"`
	}
	err := s.db.Collection("login_sessions").FindOne(ctx, bson.M{"_id": tokenKey(token), "expires_at": bson.M{"$gt": time.Now()}}).Decode(&session)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Identity{}, ErrUnauthenticated
	}
	if err != nil {
		return Identity{}, err
	}
	var u schema.User
	err = s.db.Collection("users").FindOne(ctx, bson.M{"_id": session.UserID}).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Identity{}, ErrUnauthenticated
	}
	if err != nil {
		return Identity{}, err
	}
	identity, err := s.identity(ctx, u)
	identity.ExpiresAt = session.Expires
	return identity, err
}

func (s *Store) Logout(ctx context.Context, token string) error {
	_, err := s.db.Collection("login_sessions").DeleteOne(ctx, bson.M{"_id": tokenKey(token)})
	return err
}
