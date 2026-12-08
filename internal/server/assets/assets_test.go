package assets

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"xm-hub/internal/db"
)

func TestSanitizeSVG(t *testing.T) {
	dirty := []byte(`<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://evil.com/x.dtd">
<svg viewBox="0 0 24 24" onload="alert(1)">
  <script>alert('xss')</script>
  <foreignObject><body><iframe src="https://evil.test"></iframe></body></foreignObject>
  <style>@import url("http://evil.test"); .a { fill: red; }</style>
  <a href="javascript:alert(2)"><path d="M0 0h24v24H0z" onclick="alert(3)" /></a>
  <circle cx="12" cy="12" r="6" fill="#38bdf8" />
</svg>`)

	cleaned, err := SanitizeSVG(dirty)
	if err != nil {
		t.Fatalf("SanitizeSVG failed: %v", err)
	}
	s := string(cleaned)
	for _, banned := range []string{"<script", "foreignObject", "iframe", "onload", "onclick", "javascript:", "@import", "DOCTYPE"} {
		if strings.Contains(strings.ToLower(s), strings.ToLower(banned)) {
			t.Fatalf("expected sanitized SVG not to contain %q, got: %s", banned, s)
		}
	}
	if !strings.Contains(s, "<circle") || !strings.Contains(s, "<path") {
		t.Fatalf("expected valid shapes preserved, got: %s", s)
	}

	if _, err := SanitizeSVG([]byte(`<html><body>not svg</body></html>`)); err == nil {
		t.Fatal("expected non-svg document to fail")
	}
}

func TestManagerSaveDeduplicateDelete(t *testing.T) {
	dataDir := t.TempDir()
	sqlDB, err := db.Open(dataDir)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()

	mgr := NewManager(dataDir, db.NewStore(sqlDB))
	ctx := context.Background()

	svg := []byte(`<svg viewBox="0 0 16 16"><script>bad()</script><rect width="16" height="16"/></svg>`)
	a1, err := mgr.SaveBytes(ctx, "icon", "test.svg", "image/svg+xml", svg, nil)
	if err != nil {
		t.Fatalf("SaveBytes 1: %v", err)
	}
	if !strings.HasPrefix(a1.URL, "/api/assets/icons/") || !strings.HasSuffix(a1.Filename, ".svg") {
		t.Fatalf("unexpected asset URL/filename: %+v", a1)
	}

	// Dedup same payload
	a2, err := mgr.SaveBytes(ctx, "icon", "dup.svg", "image/svg+xml", svg, nil)
	if err != nil {
		t.Fatalf("SaveBytes 2: %v", err)
	}
	if a1.ID != a2.ID {
		t.Fatalf("expected deduplicated asset ID %s, got %s", a1.ID, a2.ID)
	}

	// Save video + poster
	mp4Stub := []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0}
	posterStub := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00}
	v1, err := mgr.SaveBytes(ctx, "video", "bg.mp4", "video/mp4", mp4Stub, posterStub)
	if err != nil {
		t.Fatalf("SaveBytes video: %v", err)
	}
	if v1.ThumbURL == "" {
		t.Fatalf("expected video poster ThumbURL, got %+v", v1)
	}

	// Traversal rejection
	if _, err := mgr.ResolveAssetPath("icons", "../xmhub.db"); err == nil {
		t.Fatal("expected path traversal rejection")
	}

	// Delete video and verify files removed
	resolvedVid, err := mgr.ResolveAssetPath("videos", v1.Filename)
	if err != nil {
		t.Fatalf("ResolveAssetPath: %v", err)
	}
	if err := mgr.Delete(ctx, v1.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := os.Stat(resolvedVid); !os.IsNotExist(err) {
		t.Fatalf("expected deleted video file to be removed, stat err=%v", err)
	}
}

func TestFetchFavicon(t *testing.T) {
	dataDir := t.TempDir()
	sqlDB, err := db.Open(dataDir)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()
	mgr := NewManager(dataDir, db.NewStore(sqlDB))
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head>
			<link rel="icon" sizes="32x32" href="/icon32.png">
			<link rel="icon" type="image/svg+xml" href="/brand.svg">
		</head></html>`))
	})
	mux.HandleFunc("/brand.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte(`<svg viewBox="0 0 24 24"><script>x()</script><path d="M1 1h22v22H1z"/></svg>`))
	})
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	asset, err := mgr.FetchFavicon(ctx, srv.URL)
	if err != nil {
		t.Fatalf("FetchFavicon failed: %v", err)
	}
	if asset.Kind != "icon" || !strings.HasSuffix(asset.Filename, ".svg") {
		t.Fatalf("expected SVG favicon preferred and saved locally, got %+v", asset)
	}
}

func TestSearchAndCacheLibraryIcon(t *testing.T) {
	dataDir := t.TempDir()
	sqlDB, err := db.Open(dataDir)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()
	mgr := NewManager(dataDir, db.NewStore(sqlDB))

	hits := mgr.SearchLibrary("影音")
	if len(hits) < 3 {
		t.Fatalf("expected Chinese keyword search to match media apps, got %d", len(hits))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/svg/jellyfin.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte(`<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/></svg>`))
	})
	cdnSrv := httptest.NewServer(mux)
	defer cdnSrv.Close()

	mgr.iconLibBaseURL = cdnSrv.URL
	saved, err := mgr.CacheLibraryIcon(context.Background(), "jellyfin")
	if err != nil {
		t.Fatalf("CacheLibraryIcon failed: %v", err)
	}
	if !strings.HasPrefix(saved.URL, "/api/assets/icons/") {
		t.Fatalf("unexpected cached URL: %s", saved.URL)
	}
}
