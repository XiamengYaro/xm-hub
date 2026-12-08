package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
)

const SessionCookieName = "xm_session"

type ctxKey string

const sessionCtxKey ctxKey = "xm_session"

// SessionFromContext returns the authenticated session if present.
func SessionFromContext(ctx context.Context) (model.Session, bool) {
	s, ok := ctx.Value(sessionCtxKey).(model.Session)
	return s, ok
}

// IsRequestAuthenticated checks cookie validity or bypasses when authMode == "none".
func IsRequestAuthenticated(r *http.Request, authMode string, store *db.Store) (bool, *model.Session) {
	if authMode == "none" {
		return true, nil
	}
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return false, nil
	}
	sess, err := store.GetSessionByTokenHash(r.Context(), HashToken(cookie.Value))
	if err != nil {
		return false, nil
	}
	return true, &sess
}

// RequireAuth protects API routes unless authMode == "none".
func RequireAuth(authMode string, store *db.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ok, sess := IsRequestAuthenticated(r, authMode, store)
			if !ok {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": "unauthorized",
				})
				return
			}
			if sess != nil {
				ctx := context.WithValue(r.Context(), sessionCtxKey, *sess)
				r = r.WithContext(ctx)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SetSessionCookie writes the HttpOnly session cookie onto the HTTP response.
func SetSessionCookie(w http.ResponseWriter, r *http.Request, rawToken string, expiresAt time.Time) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
	})
}

// ClearSessionCookie deletes the session cookie from the browser.
func ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
	})
}
