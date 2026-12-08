package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func postJSON(ctx context.Context, client *http.Client, targetURL string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, strings.TrimSpace(targetURL), bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func sendFeishu(ctx context.Context, client *http.Client, cfg FeishuConfig, title, message string) error {
	if strings.TrimSpace(cfg.WebhookURL) == "" {
		return fmt.Errorf("feishu webhook_url is empty")
	}
	payload := map[string]any{
		"msg_type": "text",
		"content": map[string]string{
			"text": fmt.Sprintf("[XM-Hub] %s\n%s", title, message),
		},
	}
	if strings.TrimSpace(cfg.Secret) != "" {
		ts := time.Now().Unix()
		stringToSign := fmt.Sprintf("%d\n%s", ts, cfg.Secret)
		mac := hmac.New(sha256.New, []byte(stringToSign))
		sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))
		payload["timestamp"] = fmt.Sprintf("%d", ts)
		payload["sign"] = sign
	}
	return postJSON(ctx, client, cfg.WebhookURL, payload)
}

func sendWeCom(ctx context.Context, client *http.Client, cfg WeComConfig, title, message string) error {
	if strings.TrimSpace(cfg.WebhookURL) == "" {
		return fmt.Errorf("wecom webhook_url is empty")
	}
	return postJSON(ctx, client, cfg.WebhookURL, map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": fmt.Sprintf("### [XM-Hub] %s\n%s", title, message),
		},
	})
}

func sendBark(ctx context.Context, client *http.Client, cfg BarkConfig, title, message string) error {
	if strings.TrimSpace(cfg.ServerURL) == "" {
		return fmt.Errorf("bark server_url is empty")
	}
	return postJSON(ctx, client, cfg.ServerURL, map[string]any{
		"title": "[XM-Hub] " + title,
		"body":  message,
		"group": "XM-Hub",
	})
}

func sendTelegram(ctx context.Context, client *http.Client, cfg TelegramConfig, title, message string) error {
	if strings.TrimSpace(cfg.BotToken) == "" || strings.TrimSpace(cfg.ChatID) == "" {
		return fmt.Errorf("telegram bot_token and chat_id are required")
	}
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", strings.TrimSpace(cfg.BotToken))
	return postJSON(ctx, client, endpoint, map[string]any{
		"chat_id": strings.TrimSpace(cfg.ChatID),
		"text":    fmt.Sprintf("[XM-Hub] %s\n%s", title, message),
	})
}

func sendWebhook(ctx context.Context, client *http.Client, cfg WebhookConfig, level, source, title, message string) error {
	if strings.TrimSpace(cfg.URL) == "" {
		return fmt.Errorf("webhook url is empty")
	}
	return postJSON(ctx, client, cfg.URL, map[string]any{
		"level":   level,
		"source":  source,
		"title":   title,
		"message": message,
		"ts":      time.Now().Unix(),
	})
}
