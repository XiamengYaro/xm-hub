package assets

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"xm-hub/internal/model"
)

var (
	linkTagRe = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	attrRe    = regexp.MustCompile(`(?is)([a-zA-Z0-9_:-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
)

type iconCandidate struct {
	URL   string
	Score int
}

// FetchFavicon inspects targetURL's HTML <link> icon tags (with /favicon.ico fallback) and stores the best icon locally.
func (m *Manager) FetchFavicon(ctx context.Context, rawTarget string) (model.Asset, error) {
	target := strings.TrimSpace(rawTarget)
	if target == "" {
		return model.Asset{}, errors.New("target url is required")
	}
	if !strings.Contains(target, "://") {
		target = "http://" + target
	}
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		return model.Asset{}, errors.New("invalid url")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return model.Asset{}, errors.New("only http and https schemes are allowed")
	}

	var candidates []iconCandidate
	if htmlBody, baseURL, err := m.fetchSmallHTML(ctx, u.String()); err == nil {
		candidates = append(candidates, extractIconCandidates(htmlBody, baseURL)...)
	}

	// Always add /favicon.ico fallback at origin
	originFav := &url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/favicon.ico"}
	candidates = append(candidates, iconCandidate{URL: originFav.String(), Score: 1})

	// Sort candidates descending by score
	for i := 0; i < len(candidates); i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[j].Score > candidates[i].Score {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}

	seen := make(map[string]bool)
	var lastErr error
	for _, cand := range candidates {
		if seen[cand.URL] {
			continue
		}
		seen[cand.URL] = true
		data, mimeHint, fileName, err := m.downloadIconBytes(ctx, cand.URL)
		if err != nil {
			lastErr = err
			continue
		}
		saved, err := m.SaveBytes(ctx, "icon", fileName, mimeHint, data, nil)
		if err != nil {
			lastErr = err
			continue
		}
		return saved, nil
	}

	if lastErr != nil {
		return model.Asset{}, lastErr
	}
	return model.Asset{}, errors.New("no valid favicon found")
}

func (m *Manager) fetchSmallHTML(ctx context.Context, targetURL string) (string, *url.URL, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("User-Agent", "XM-Hub-Favicon/1.0")
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", nil, errors.New("page returned error status")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return "", nil, err
	}
	return string(raw), resp.Request.URL, nil
}

func (m *Manager) downloadIconBytes(ctx context.Context, iconURL string) ([]byte, string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, iconURL, nil)
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("User-Agent", "XM-Hub-Favicon/1.0")
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, "", "", errors.New("icon download failed")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxIconBytes+1))
	if err != nil {
		return nil, "", "", err
	}
	if len(data) > MaxIconBytes {
		return nil, "", "", errors.New("remote icon exceeds 2MB")
	}

	parsed, _ := url.Parse(iconURL)
	fileName := "favicon.ico"
	if parsed != nil && parsed.Path != "" {
		parts := strings.Split(parsed.Path, "/")
		if last := parts[len(parts)-1]; last != "" {
			fileName = last
		}
	}
	return data, resp.Header.Get("Content-Type"), fileName, nil
}

func extractIconCandidates(htmlBody string, base *url.URL) []iconCandidate {
	tags := linkTagRe.FindAllString(htmlBody, 64)
	var out []iconCandidate
	for _, tag := range tags {
		attrs := map[string]string{}
		for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
			k := strings.ToLower(m[1])
			v := m[2]
			if v == "" {
				v = m[3]
			}
			if v == "" {
				v = m[4]
			}
			attrs[k] = v
		}

		rel := strings.ToLower(attrs["rel"])
		href := strings.TrimSpace(attrs["href"])
		if href == "" || !strings.Contains(rel, "icon") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(href), "data:") {
			continue
		}

		ref, err := url.Parse(href)
		if err != nil {
			continue
		}
		resolved := base.ResolveReference(ref)
		if resolved.Scheme != "http" && resolved.Scheme != "https" {
			continue
		}

		score := 20
		if strings.Contains(rel, "apple-touch-icon") {
			score = 120
		}
		if strings.Contains(strings.ToLower(attrs["type"]), "svg") || strings.HasSuffix(strings.ToLower(resolved.Path), ".svg") {
			score = 200
		} else if sz := parseIconSize(attrs["sizes"]); sz > 0 {
			score += sz
		}

		out = append(out, iconCandidate{URL: resolved.String(), Score: score})
	}
	return out
}

func parseIconSize(sizes string) int {
	best := 0
	for _, tok := range strings.Fields(strings.ToLower(sizes)) {
		parts := strings.Split(tok, "x")
		if len(parts) == 2 {
			if w, err := strconv.Atoi(parts[0]); err == nil && w > best {
				best = w
			}
		}
	}
	return best
}
