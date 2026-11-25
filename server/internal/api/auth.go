package api

import (
	"errors"
	"net/http"
	"slices"

	"collectionmanager/internal/store"
)

const cookieName = "operator_session"

func (a *api) authRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", withResponse(a.login))
	mux.HandleFunc("POST /api/auth/logout", withResponse(a.logout))
	mux.HandleFunc("GET /api/auth/me", serve(func(r *http.Request) (int, any, error) {
		user, err := a.current(r)
		return 200, user, err
	}))
}

type authorized func(*http.Request, store.Identity) (int, any, error)

func (a *api) protected(permission string, fn authorized) http.HandlerFunc {
	return serve(func(r *http.Request) (int, any, error) {
		u, err := a.current(r)
		if err != nil {
			return 0, nil, err
		}
		if !slices.Contains(u.Permissions, permission) {
			return 0, nil, store.ErrScope
		}
		return fn(r, u)
	})
}

func sessionCookie(r *http.Request, value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: cookieName, Value: value, Path: "/api", HttpOnly: true, Secure: r.TLS != nil || r.URL.Scheme == "https" || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: maxAge}
}

func (a *api) login(w http.ResponseWriter, r *http.Request) (int, any, error) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(r, &input); err != nil {
		return 0, nil, err
	}
	user, token, err := a.store.Login(r.Context(), input.Email, input.Password)
	if errors.Is(err, store.ErrUnauthenticated) {
		return 0, nil, problem{401, "Email or password is incorrect."}
	}
	if err != nil {
		return 0, nil, err
	}
	http.SetCookie(w, sessionCookie(r, token, int(store.LoginLifetime.Seconds())))
	return 200, user, nil
}

func (a *api) current(r *http.Request) (store.Identity, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return store.Identity{}, problem{401, "Sign in to continue."}
	}
	user, err := a.store.CurrentUser(r.Context(), cookie.Value)
	if errors.Is(err, store.ErrUnauthenticated) {
		return user, problem{401, "Sign in to continue."}
	}
	if expected := r.Header.Get("X-Operator-ID"); err == nil && expected != "" && expected != user.ID.Hex() {
		return store.Identity{}, problem{401, "Signed-in user changed."}
	}
	return user, err
}
func (a *api) logout(w http.ResponseWriter, r *http.Request) (int, any, error) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if err := a.store.Logout(r.Context(), cookie.Value); err != nil {
			return 0, nil, err
		}
	}
	http.SetCookie(w, sessionCookie(r, "", -1))
	return 204, nil, nil
}
