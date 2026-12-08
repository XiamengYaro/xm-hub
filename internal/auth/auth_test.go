package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
)

func TestArgon2idPasswordHashVerify(t *testing.T) {
	hash, err := HashPassword("s3cr3t-nas-pass")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	ok, err := VerifyPassword("s3cr3t-nas-pass", hash)
	if err != nil || !ok {
		t.Fatalf("expected password verification to succeed, ok=%v err=%v", ok, err)
	}

	ok, err = VerifyPassword("wrong-password", hash)
	if err != nil || ok {
		t.Fatalf("expected wrong password to fail, ok=%v err=%v", ok, err)
	}

	if _, err := HashPassword("12"); err == nil {
		t.Fatal("expected short password error")
	}
}

func TestTokenAndRateLimiter(t *testing.T) {
	t1, err := GenerateToken()
	t2, err2 := GenerateToken()
	if err != nil || err2 != nil || t1 == "" || t1 == t2 {
		t.Fatalf("unexpected tokens: %q, %q (%v, %v)", t1, t2, err, err2)
	}
	if HashToken(t1) != HashToken(t1) || HashToken(t1) == HashToken(t2) {
		t.Fatal("HashToken should be deterministic and collision-free")
	}

	rl := NewRateLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !rl.Allow("10.0.0.5") {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	if rl.Allow("10.0.0.5") {
		t.Fatal("4th attempt should be rate limited")
	}
	if !rl.Allow("10.0.0.6") {
		t.Fatal("independent IP should be allowed")
	}
}

func TestRequireAuthMiddleware(t *testing.T) {
	sqlDB, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()

	store := db.NewStore(sqlDB)
	ctx := context.Background()
	hash, _ := HashPassword("adminpass")
	admin, err := store.CreateAdmin(ctx, "admin", hash)
	if err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}

	rawToken, _ := GenerateToken()
	if err := store.CreateSession(ctx, model.Session{
		TokenHash: HashToken(rawToken),
		UserID:    admin.ID,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// 1. authMode=none bypasses auth
	noneMW := RequireAuth("none", store)(okHandler)
	rr := httptest.NewRecorder()
	noneMW.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/dashboard", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 in none mode, got %d", rr.Code)
	}

	// 2. authMode=local rejects unauthenticated request
	localMW := RequireAuth("local", store)(okHandler)
	rr = httptest.NewRecorder()
	localMW.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/dashboard", nil))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without cookie, got %d", rr.Code)
	}

	// 3. authMode=local accepts valid session cookie
	rr = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: rawToken})
	localMW.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid cookie, got %d", rr.Code)
	}

	// 4. deleted session fails
	_ = store.DeleteSession(ctx, HashToken(rawToken))
	rr = httptest.NewRecorder()
	localMW.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after session deleted, got %d", rr.Code)
	}
}
