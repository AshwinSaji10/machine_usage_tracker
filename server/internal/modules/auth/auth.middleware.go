package auth

import (
	"net/http"
	"slices"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/store"
)

const cookieName = "operator_session"

// Sessions resolves the current user and permissions from the server-side session.
type Sessions struct{ store *store.Store }

func NewSessions(storage *store.Store) *Sessions { return &Sessions{store: storage} }

type Handler func(*http.Request, store.Identity) (int, any, error)

func (s *Sessions) SignedIn(handle Handler) http.HandlerFunc {
	return httpapi.Serve(func(r *http.Request) (int, any, error) {
		u, err := s.current(r)
		if err != nil {
			return 0, nil, err
		}
		return handle(r, u)
	})
}

func (s *Sessions) Require(permission string, handle Handler) http.HandlerFunc {
	return s.SignedIn(func(r *http.Request, u store.Identity) (int, any, error) {
		if !slices.Contains(u.Permissions, permission) {
			return 0, nil, store.ErrScope
		}
		return handle(r, u)
	})
}
