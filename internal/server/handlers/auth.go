package handlers

import (
	"net/http"
	"strings"
	"time"

	"xm-hub/internal/auth"
	"xm-hub/internal/model"
)

type AuthHandler struct {
	deps *Deps
}

func NewAuthHandler(deps *Deps) *AuthHandler {
	return &AuthHandler{deps: deps}
}

type credentialsReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Setup(w http.ResponseWriter, r *http.Request) {
	if h.deps.AuthMode == "none" {
		writeError(w, http.StatusBadRequest, "setup disabled when XM_AUTH_MODE=none")
		return
	}

	ctx := r.Context()
	hasAdmin, err := h.deps.Store.HasAdmin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if hasAdmin {
		writeError(w, http.StatusConflict, "admin account already initialized")
		return
	}

	var req credentialsReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	username := strings.TrimSpace(req.Username)
	if len(username) < 2 || len(req.Password) < 4 {
		writeError(w, http.StatusBadRequest, "username (>=2 chars) and password (>=4 chars) required")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	user, err := h.deps.Store.CreateAdmin(ctx, username, hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := h.issueSession(w, r, user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":       true,
		"username": user.Username,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if h.deps.AuthMode == "none" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}

	ip := auth.ClientIP(r)
	if !h.deps.Limiter.Allow(ip) {
		writeError(w, http.StatusTooManyRequests, "too many login attempts, please wait 5 minutes")
		return
	}

	var req credentialsReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctx := r.Context()
	user, err := h.deps.Store.GetAdminByUsername(ctx, strings.TrimSpace(req.Username))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	ok, err := auth.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	if err := h.issueSession(w, r, user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"username": user.Username,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil && cookie.Value != "" {
		_ = h.deps.Store.DeleteSession(r.Context(), auth.HashToken(cookie.Value))
	}
	auth.ClearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *AuthHandler) issueSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	rawToken, err := auth.GenerateToken()
	if err != nil {
		return err
	}
	expiresAt := time.Now().UTC().Add(30 * 24 * time.Hour)
	err = h.deps.Store.CreateSession(r.Context(), model.Session{
		TokenHash: auth.HashToken(rawToken),
		UserID:    userID,
		UserAgent: r.UserAgent(),
		IPAddr:    auth.ClientIP(r),
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return err
	}
	auth.SetSessionCookie(w, r, rawToken, expiresAt)
	return nil
}
