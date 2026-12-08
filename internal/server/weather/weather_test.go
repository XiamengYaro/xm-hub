package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestWeatherFetchCacheAndOfflineFallback(t *testing.T) {
	var hits atomic.Int32
	forecastSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"current": {
				"temperature_2m": 18.4,
				"relative_humidity_2m": 62,
				"weather_code": 63,
				"is_day": 1,
				"wind_speed_10m": 11.2
			},
			"daily": {
				"sunrise": ["2026-12-07T07:15"],
				"sunset": ["2026-12-07T16:52"]
			}
		}`))
	}))
	defer forecastSrv.Close()

	geocodeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"results": [
				{"name": "北京市", "admin1": "北京", "country": "中国", "latitude": 39.9075, "longitude": 116.3972}
			]
		}`))
	}))
	defer geocodeSrv.Close()

	svc := NewService()
	svc.forecastBaseURL = forecastSrv.URL
	svc.geocodeBaseURL = geocodeSrv.URL

	ctx := context.Background()
	res1 := svc.GetWeather(ctx, 39.9042, 116.4074)
	if !res1.Available || res1.Bucket != 2 || res1.Label != "中雨" || !res1.IsDay || res1.Sunrise == "" {
		t.Fatalf("unexpected weather response: %+v", res1)
	}

	// Second call within TTL must hit cache
	res2 := svc.GetWeather(ctx, 39.9042, 116.4074)
	if res2.TempC != res1.TempC || hits.Load() != 1 {
		t.Fatalf("expected cached hit count 1, got %d", hits.Load())
	}

	// City search
	cities := svc.SearchCity(ctx, "北京")
	if len(cities) != 1 || cities[0].Name != "北京市" {
		t.Fatalf("unexpected geocode results: %+v", cities)
	}

	// Offline graceful fallback on uncached coordinates when upstream unreachable
	svc.forecastBaseURL = "http://127.0.0.1:1"
	offline := svc.GetWeather(ctx, 31.2304, 121.4737)
	if offline.Available || offline.Label != "离线" {
		t.Fatalf("expected offline fallback, got %+v", offline)
	}
}
