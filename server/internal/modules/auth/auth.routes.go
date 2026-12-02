package auth

import (
	"net/http"

	"collectionmanager/internal/httpapi"
)

func (s *Sessions) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", httpapi.WithResponse(s.login))
	mux.HandleFunc("POST /api/auth/logout", httpapi.WithResponse(s.logout))
	mux.HandleFunc("GET /api/auth/me", httpapi.Serve(s.me))
}
