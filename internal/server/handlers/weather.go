package handlers

import (
	"net/http"
	"strconv"
	"strings"
)

type WeatherHandler struct {
	deps *Deps
}

func NewWeatherHandler(deps *Deps) *WeatherHandler {
	return &WeatherHandler{deps: deps}
}

func (h *WeatherHandler) Get(w http.ResponseWriter, r *http.Request) {
	if h.deps.Weather == nil {
		writeError(w, http.StatusServiceUnavailable, "weather service unavailable")
		return
	}
	lat := 39.9042
	lon := 116.4074
	if raw := strings.TrimSpace(r.URL.Query().Get("lat")); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			lat = v
		}
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("lon")); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			lon = v
		}
	}
	res := h.deps.Weather.GetWeather(r.Context(), lat, lon)
	writeJSON(w, http.StatusOK, res)
}

func (h *WeatherHandler) Geocode(w http.ResponseWriter, r *http.Request) {
	if h.deps.Weather == nil {
		writeError(w, http.StatusServiceUnavailable, "weather service unavailable")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	writeJSON(w, http.StatusOK, h.deps.Weather.SearchCity(r.Context(), q))
}
