package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

// TemplateBarrelman is a minimal working barrelman: it POSTs each
// alert as JSON to the configured endpoint. Replace Notify with
// calls to your channel's API (chat bot, SMTP, ticketing, …).
type TemplateBarrelman struct {
	endpoint string
	token    string
}

func (b *TemplateBarrelman) Init(config map[string]string) error {
	b.endpoint = strings.TrimSpace(config["endpoint"])
	if b.endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	b.token = strings.TrimSpace(config["token"])
	return nil
}

func (b *TemplateBarrelman) Notify(alert plugins.Alert) error {
	body, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("marshal alert: %w", err)
	}
	// TODO: deliver through your channel here. This template POSTs
	// the alert JSON to the configured endpoint; adapt the request
	// (auth scheme, payload shape, signing) to your service.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if b.token != "" {
		req.Header.Set("Authorization", "Bearer "+b.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("deliver alert: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("endpoint returned %s: %s", resp.Status, strings.TrimSpace(string(snippet)))
	}
	slog.Info("alert delivered", "event", alert.Event, "severity", alert.Severity, "title", alert.Title, "cluster", alert.ClusterName)
	return nil
}
