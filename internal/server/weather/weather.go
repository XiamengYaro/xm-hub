package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

type WeatherResponse struct {
	Available   bool    `json:"available"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	TempC       float64 `json:"temp_c"`
	Humidity    int     `json:"humidity"`
	WindKmh     float64 `json:"wind_kmh"`
	WeatherCode int     `json:"weather_code"`
	Bucket      int     `json:"bucket"` // 0: clear, 1: cloudy, 2: rain, 3: snow
	Label       string  `json:"label"`
	IsDay       bool    `json:"is_day"`
	Sunrise     string  `json:"sunrise,omitempty"`
	Sunset      string  `json:"sunset,omitempty"`
	UpdatedAt   int64   `json:"updated_at"`
}

type CityOption struct {
	Name      string  `json:"name"`
	Admin1    string  `json:"admin1,omitempty"`
	Country   string  `json:"country,omitempty"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type cachedWeather struct {
	data      WeatherResponse
	expiresAt time.Time
}

// Service proxies Open-Meteo Forecast & Geocoding APIs with 30-minute TTL caching and offline fallback.
type Service struct {
	httpClient      *http.Client
	forecastBaseURL string
	geocodeBaseURL  string
	cacheTTL        time.Duration

	mu    sync.RWMutex
	cache map[string]cachedWeather
}

func NewService() *Service {
	return &Service{
		httpClient:      &http.Client{Timeout: 5 * time.Second},
		forecastBaseURL: "https://api.open-meteo.com/v1/forecast",
		geocodeBaseURL:  "https://geocoding-api.open-meteo.com/v1/search",
		cacheTTL:        30 * time.Minute,
		cache:           make(map[string]cachedWeather),
	}
}

func (s *Service) GetWeather(ctx context.Context, lat, lon float64) WeatherResponse {
	key := fmt.Sprintf("%.2f,%.2f", lat, lon)
	now := time.Now()

	s.mu.RLock()
	entry, ok := s.cache[key]
	s.mu.RUnlock()
	if ok && now.Before(entry.expiresAt) {
		return entry.data
	}

	fetched, err := s.fetchForecast(ctx, lat, lon)
	if err != nil {
		if ok {
			return entry.data
		}
		h := now.Hour()
		return WeatherResponse{
			Available: false,
			Lat:       lat,
			Lon:       lon,
			Bucket:    0,
			Label:     "离线",
			IsDay:     h >= 6 && h < 18,
			UpdatedAt: now.Unix(),
		}
	}

	s.mu.Lock()
	s.cache[key] = cachedWeather{
		data:      fetched,
		expiresAt: now.Add(s.cacheTTL),
	}
	s.mu.Unlock()
	return fetched
}

func (s *Service) fetchForecast(ctx context.Context, lat, lon float64) (WeatherResponse, error) {
	u := fmt.Sprintf(
		"%s?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,weather_code,is_day,wind_speed_10m&daily=sunrise,sunset&timezone=auto&forecast_days=1",
		s.forecastBaseURL, lat, lon,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return WeatherResponse{}, err
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return WeatherResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return WeatherResponse{}, fmt.Errorf("open-meteo status %d", resp.StatusCode)
	}

	var raw struct {
		Current struct {
			TempC       float64 `json:"temperature_2m"`
			Humidity    int     `json:"relative_humidity_2m"`
			WeatherCode int     `json:"weather_code"`
			IsDay       int     `json:"is_day"`
			WindKmh     float64 `json:"wind_speed_10m"`
		} `json:"current"`
		Daily struct {
			Sunrise []string `json:"sunrise"`
			Sunset  []string `json:"sunset"`
		} `json:"daily"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return WeatherResponse{}, err
	}

	bucket, label := MapWMOCode(raw.Current.WeatherCode)
	res := WeatherResponse{
		Available:   true,
		Lat:         lat,
		Lon:         lon,
		TempC:       raw.Current.TempC,
		Humidity:    raw.Current.Humidity,
		WindKmh:     raw.Current.WindKmh,
		WeatherCode: raw.Current.WeatherCode,
		Bucket:      bucket,
		Label:       label,
		IsDay:       raw.Current.IsDay == 1,
		UpdatedAt:   time.Now().Unix(),
	}
	if len(raw.Daily.Sunrise) > 0 {
		res.Sunrise = raw.Daily.Sunrise[0]
	}
	if len(raw.Daily.Sunset) > 0 {
		res.Sunset = raw.Daily.Sunset[0]
	}
	return res, nil
}

func (s *Service) SearchCity(ctx context.Context, query string) []CityOption {
	if query == "" {
		return []CityOption{}
	}
	u := fmt.Sprintf("%s?name=%s&count=6&language=zh&format=json", s.geocodeBaseURL, url.QueryEscape(query))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return []CityOption{}
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return []CityOption{}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return []CityOption{}
	}

	var raw struct {
		Results []CityOption `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil || raw.Results == nil {
		return []CityOption{}
	}
	return raw.Results
}

// MapWMOCode translates Open-Meteo WMO weather codes into ambient bucket (0:clear, 1:cloudy, 2:rain, 3:snow) and Chinese label.
func MapWMOCode(code int) (bucket int, label string) {
	switch {
	case code == 0:
		return 0, "晴朗"
	case code == 1 || code == 2:
		return 1, "多云"
	case code == 3:
		return 1, "阴天"
	case code == 45 || code == 48:
		return 1, "雾"
	case code >= 51 && code <= 67, code >= 80 && code <= 82:
		if code >= 63 || code >= 81 {
			return 2, "中雨"
		}
		return 2, "小雨"
	case code >= 71 && code <= 77, code == 85 || code == 86:
		return 3, "降雪"
	case code >= 95:
		return 2, "雷阵雨"
	default:
		return 1, "多云"
	}
}
