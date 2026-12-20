package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"personal-server/internal/httputil"
)

const webhookSettingsKey = "notification_webhooks"

type WebhookConfig struct {
	Enabled           bool   `json:"enabled"`
	MinLevel          string `json:"minLevel"` // "info" | "warning" | "critical"
	DiscordEnabled    bool   `json:"discordEnabled"`
	DiscordWebhookURL string `json:"discordWebhookUrl"`
	TelegramEnabled   bool   `json:"telegramEnabled"`
	TelegramBotToken  string `json:"telegramBotToken"`
	TelegramChatID    string `json:"telegramChatId"`
}

func normalizeMinLevel(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "info":
		return "info"
	case "critical":
		return "critical"
	default:
		return "warning"
	}
}

func levelRank(level string) int {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "critical", "error":
		return 3
	case "warning":
		return 2
	default:
		return 1
	}
}

func shouldNotifyLevel(minLevel, eventLevel string) bool {
	return levelRank(eventLevel) >= levelRank(normalizeMinLevel(minLevel))
}

func validateHTTPURL(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" {
		return "", false
	}
	return trimmed, true
}

func (s *Service) GetWebhookConfig() WebhookConfig {
	cfg := WebhookConfig{
		MinLevel: "warning",
	}
	if s.db == nil {
		return cfg
	}
	var raw string
	if err := s.db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, webhookSettingsKey).Scan(&raw); err != nil {
		return cfg
	}
	_ = json.Unmarshal([]byte(raw), &cfg)
	cfg.MinLevel = normalizeMinLevel(cfg.MinLevel)
	return cfg
}

func (s *Service) SaveWebhookConfig(cfg WebhookConfig) (WebhookConfig, error) {
	cfg.MinLevel = normalizeMinLevel(cfg.MinLevel)
	cfg.DiscordWebhookURL = strings.TrimSpace(cfg.DiscordWebhookURL)
	cfg.TelegramBotToken = strings.TrimSpace(cfg.TelegramBotToken)
	cfg.TelegramChatID = strings.TrimSpace(cfg.TelegramChatID)

	if cfg.DiscordEnabled {
		cleanURL, ok := validateHTTPURL(cfg.DiscordWebhookURL)
		if !ok {
			return WebhookConfig{}, errors.New("유효한 Discord 웹훅 URL(https://...)을 입력하세요.")
		}
		cfg.DiscordWebhookURL = cleanURL
	}
	if cfg.TelegramEnabled {
		if cfg.TelegramBotToken == "" || cfg.TelegramChatID == "" {
			return WebhookConfig{}, errors.New("Telegram 봇 토큰과 채팅 ID를 모두 입력하세요.")
		}
	}

	encoded, err := json.Marshal(cfg)
	if err != nil {
		return WebhookConfig{}, err
	}
	_, err = s.db.Exec(
		`INSERT INTO app_settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		webhookSettingsKey,
		string(encoded),
		time.Now().Unix(),
	)
	if err != nil {
		return WebhookConfig{}, err
	}
	return cfg, nil
}

func (s *Service) dispatchPushAsync(level, category, title, message string) {
	cfg := s.GetWebhookConfig()
	if !cfg.Enabled {
		return
	}
	if !cfg.DiscordEnabled && !cfg.TelegramEnabled {
		return
	}
	if !shouldNotifyLevel(cfg.MinLevel, level) {
		return
	}

	telegramAPIBase := s.telegramAPIBase
	client := s.httpClient
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = deliverWebhookPush(ctx, client, cfg, telegramAPIBase, level, category, title, message)
	}()
}

func deliverWebhookPush(ctx context.Context, client *http.Client, cfg WebhookConfig, telegramAPIBase, level, category, title, message string) error {
	if client == nil {
		client = http.DefaultClient
	}
	var errs []string
	sent := 0

	if cfg.DiscordEnabled && cfg.DiscordWebhookURL != "" {
		sent++
		if err := sendDiscordWebhook(ctx, client, cfg.DiscordWebhookURL, level, category, title, message); err != nil {
			errs = append(errs, "Discord: "+err.Error())
		}
	}
	if cfg.TelegramEnabled && cfg.TelegramBotToken != "" && cfg.TelegramChatID != "" {
		sent++
		if err := sendTelegramMessage(ctx, client, telegramAPIBase, cfg.TelegramBotToken, cfg.TelegramChatID, level, category, title, message); err != nil {
			errs = append(errs, "Telegram: "+err.Error())
		}
	}
	if sent == 0 {
		return errors.New("활성화된 알림 채널(Discord 또는 Telegram)이 없습니다.")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, " / "))
	}
	return nil
}

func sendDiscordWebhook(ctx context.Context, client *http.Client, webhookURL, level, category, title, message string) error {
	color := 0x0086E5
	badge := "INFO"
	switch strings.ToLower(level) {
	case "critical", "error":
		color = 0xE11D48
		badge = "CRITICAL"
	case "warning":
		color = 0xF59E0B
		badge = "WARNING"
	}

	payload := map[string]any{
		"embeds": []map[string]any{
			{
				"title":       fmt.Sprintf("[%s] %s", badge, title),
				"description": message,
				"color":       color,
				"timestamp":   time.Now().UTC().Format(time.RFC3339),
				"footer": map[string]string{
					"text": fmt.Sprintf("Personal Server · %s", category),
				},
			},
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		detail := strings.TrimSpace(string(raw))
		if detail != "" {
			return fmt.Errorf("HTTP %d (%s)", resp.StatusCode, detail)
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

func sendTelegramMessage(ctx context.Context, client *http.Client, apiBase, botToken, chatID, level, category, title, message string) error {
	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	if base == "" {
		base = "https://api.telegram.org"
	}
	badge := "[정보]"
	switch strings.ToLower(level) {
	case "critical", "error":
		badge = "[심각]"
	case "warning":
		badge = "[경고]"
	}

	text := fmt.Sprintf("%s %s\n분류: %s\n%s\n시각: %s",
		badge,
		title,
		category,
		message,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", base, url.PathEscape(botToken))
	payload := map[string]any{
		"chat_id": chatID,
		"text":    text,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		detail := strings.TrimSpace(string(raw))
		if detail != "" {
			return fmt.Errorf("HTTP %d (%s)", resp.StatusCode, detail)
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

func (s *Service) handleGetWebhooks(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, s.GetWebhookConfig())
}

func (s *Service) handleSaveWebhooks(w http.ResponseWriter, r *http.Request) {
	var req WebhookConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}
	saved, err := s.SaveWebhookConfig(req)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, saved)
}

func (s *Service) handleTestWebhooks(w http.ResponseWriter, r *http.Request) {
	cfg := s.GetWebhookConfig()
	if r.ContentLength > 0 {
		var override WebhookConfig
		if err := json.NewDecoder(r.Body).Decode(&override); err == nil {
			cfg = override
		}
	}
	if cfg.DiscordEnabled {
		if clean, ok := validateHTTPURL(cfg.DiscordWebhookURL); ok {
			cfg.DiscordWebhookURL = clean
		} else {
			httputil.WriteError(w, http.StatusBadRequest, "유효한 Discord 웹훅 URL을 입력하세요.")
			return
		}
	}
	if cfg.TelegramEnabled && (strings.TrimSpace(cfg.TelegramBotToken) == "" || strings.TrimSpace(cfg.TelegramChatID) == "") {
		httputil.WriteError(w, http.StatusBadRequest, "Telegram 봇 토큰과 채팅 ID를 모두 입력하세요.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	err := deliverWebhookPush(
		ctx,
		s.httpClient,
		cfg,
		s.telegramAPIBase,
		"warning",
		"system",
		"테스트 푸시 알림",
		"Personal Server 외부 푸시 알림 연동이 정상적으로 작동합니다.",
	)
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "테스트 알림 발송 실패: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}
