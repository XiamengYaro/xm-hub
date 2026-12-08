//go:build linux

package sys

import (
	"context"
	"strings"

	"github.com/shirou/gopsutil/v4/sensors"
)

func collectTemp(ctx context.Context, _ string) *float64 {
	temps, err := sensors.TemperaturesWithContext(ctx)
	if err != nil || len(temps) == 0 {
		return nil
	}

	// Prefer CPU package/tctl/core temperatures
	var fallback *float64
	for _, t := range temps {
		if t.Temperature <= 0 || t.Temperature > 150 {
			continue
		}
		key := strings.ToLower(t.SensorKey)
		if strings.Contains(key, "package") || strings.Contains(key, "tctl") || strings.Contains(key, "coretemp") || strings.Contains(key, "cpu") {
			v := round2(t.Temperature)
			return &v
		}
		if fallback == nil {
			v := round2(t.Temperature)
			fallback = &v
		}
	}
	return fallback
}
