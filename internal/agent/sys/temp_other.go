//go:build !linux

package sys

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func collectTemp(ctx context.Context, lhmURL string) *float64 {
	if strings.TrimSpace(lhmURL) == "" {
		return nil
	}

	reqCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, lhmURL, nil)
	if err != nil {
		return nil
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var root lhmNode
	if err := json.NewDecoder(resp.Body).Decode(&root); err != nil {
		return nil
	}
	return findLHMCPUTemp(&root)
}

type lhmNode struct {
	Text     string    `json:"Text"`
	Value    string    `json:"Value"`
	SensorId string    `json:"SensorId"`
	Children []lhmNode `json:"Children"`
}

func findLHMCPUTemp(node *lhmNode) *float64 {
	if node == nil {
		return nil
	}
	lowerText := strings.ToLower(node.Text)
	if (strings.Contains(lowerText, "cpu package") || strings.Contains(lowerText, "core max") || strings.Contains(lowerText, "tctl")) &&
		strings.Contains(node.Value, "°C") {
		numStr := strings.TrimSpace(strings.Split(node.Value, "°C")[0])
		numStr = strings.ReplaceAll(numStr, ",", ".")
		if v, err := strconv.ParseFloat(numStr, 64); err == nil && v > 0 && v < 150 {
			r := round2(v)
			return &r
		}
	}
	for i := range node.Children {
		if found := findLHMCPUTemp(&node.Children[i]); found != nil {
			return found
		}
	}
	return nil
}
