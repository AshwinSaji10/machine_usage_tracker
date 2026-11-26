package auth

import (
	"errors"
	"net/http"

	"collectionmanager/internal/httpapi"
	"collectionmanager/internal/store"
)

func sessionCookie(r *http.Request, value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: cookieName, Value: value, Path: "/api", HttpOnly: true, Secure: r.TLS != nil || r.URL.Scheme == "https" || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: maxAge}
}

func (s *Sessions) login(w http.ResponseWriter, r *http.Request) (int, any, error) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpapi.Decode(r, &input); err != nil {
		return 0, nil, err
	}
	user, token, err := s.store.Login(r.Context(), input.Email, input.Password)
	if errors.Is(err, store.ErrUnauthenticated) {
		return 0, nil, httpapi.Error(401, "Email or password is incorrect.")
	}
	if err != nil {
		return 0, nil, err
	}
	http.SetCookie(w, sessionCookie(r, token, int(store.LoginLifetime.Seconds())))
	return 200, user, nil
}

func (s *Sessions) current(r *http.Request) (store.Identity, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return store.Identity{}, httpapi.Error(401, "Sign in to continue.")
	}
	user, err := s.store.CurrentUser(r.Context(), cookie.Value)
	if errors.Is(err, store.ErrUnauthenticated) {
		return user, httpapi.Error(401, "Sign in to continue.")
	}
	if expected := r.Header.Get("X-Operator-ID"); err == nil && expected != "" && expected != user.ID.Hex() {
		return store.Identity{}, httpapi.Error(401, "Signed-in user changed.")
	}
	return user, err
}

func (s *Sessions) logout(w http.ResponseWriter, r *http.Request) (int, any, error) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if err := s.store.Logout(r.Context(), cookie.Value); err != nil {
			return 0, nil, err
		}
	}
	http.SetCookie(w, sessionCookie(r, "", -1))
	return 204, nil, nil
}

func (s *Sessions) me(r *http.Request) (int, any, error) {
	user, err := s.current(r)
	return 200, user, err
}
