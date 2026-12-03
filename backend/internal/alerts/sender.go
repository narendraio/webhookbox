package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// SMTPConfig configures email delivery. Email alerts are unavailable without Host.
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// Sender delivers notifications over HTTP (Slack, Discord, generic webhook) or SMTP.
type Sender struct {
	HTTP *http.Client // must be SSRF-guarded (netguard.NewClient)
	SMTP SMTPConfig
}

// ErrEmailNotConfigured is returned for email alerts when SMTP is not set up.
var ErrEmailNotConfigured = errors.New("email delivery is not configured on this server (set SMTP_HOST)")

func (s *Sender) Send(ctx context.Context, n Notification) error {
	switch n.Alert.Channel {
	case "slack":
		return s.postJSON(ctx, n.Alert.Target, map[string]any{"text": slackText(n)})
	case "discord":
		return s.postJSON(ctx, n.Alert.Target, map[string]any{"content": truncate(plainText(n), 1900)})
	case "webhook":
		return s.postJSON(ctx, n.Alert.Target, webhookPayload(n))
	case "email":
		return s.sendEmail(n)
	}
	return fmt.Errorf("unknown channel %q", n.Alert.Channel)
}

func (s *Sender) postJSON(ctx context.Context, target string, payload any) error {
	body, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "WebhookBox-Alerts/1.0")
	res, err := s.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	snippet, _ := io.ReadAll(io.LimitReader(res.Body, 300))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("target responded %d: %s", res.StatusCode, strings.TrimSpace(string(snippet)))
	}
	return nil
}

func (s *Sender) sendEmail(n Notification) error {
	if s.SMTP.Host == "" {
		return ErrEmailNotConfigured
	}
	to, err := mail.ParseAddress(n.Alert.Target)
	if err != nil {
		return fmt.Errorf("invalid email address: %w", err)
	}
	from := s.SMTP.From
	if from == "" {
		from = "webhookbox@" + s.SMTP.Host
	}
	subject := strings.NewReplacer("\r", " ", "\n", " ").Replace("[WebhookBox] " + n.Title)
	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n",
		from, to.Address, subject, n.SentAt.Format(time.RFC1123Z))
	msg.WriteString(strings.ReplaceAll(plainText(n), "\n", "\r\n"))

	var auth smtp.Auth
	if s.SMTP.Username != "" {
		auth = smtp.PlainAuth("", s.SMTP.Username, s.SMTP.Password, s.SMTP.Host)
	}
	addr := net.JoinHostPort(s.SMTP.Host, strconv.Itoa(s.SMTP.Port))
	return smtp.SendMail(addr, auth, from, []string{to.Address}, msg.Bytes())
}

func icon(kind string) string {
	switch kind {
	case "status_class":
		return "⚠️"
	case "silence":
		return "🔕"
	case "recovered":
		return "✅"
	case "test":
		return "🧪"
	}
	return "🔔"
}

func plainText(n Notification) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n%s\n", icon(n.Kind), n.Title, n.Text)
	fmt.Fprintf(&b, "\nAlert: %s · Project: %s\n%s\n", n.Alert.Name, n.Project, n.Link)
	return b.String()
}

func slackText(n Notification) string {
	esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return fmt.Sprintf("%s *%s*\n%s\n<%s|Open in WebhookBox> · _%s_",
		icon(n.Kind), esc.Replace(n.Title), esc.Replace(n.Text), n.Link, esc.Replace(n.Alert.Name))
}

func webhookPayload(n Notification) map[string]any {
	p := map[string]any{
		"type":    "webhookbox.alert",
		"kind":    n.Kind,
		"title":   n.Title,
		"message": n.Text,
		"alert":   map[string]any{"id": n.Alert.ID, "name": n.Alert.Name, "trigger": n.Alert.Trigger},
		"project": map[string]any{"id": n.Alert.ProjectID, "name": n.Project},
		"scope":   n.Scope,
		"url":     n.Link,
		"sent_at": n.SentAt,
	}
	if n.Alert.EndpointID != nil {
		p["endpoint_id"] = n.Alert.EndpointID
	}
	if n.Count > 0 {
		p["count"] = n.Count
	}
	if n.Latest != nil {
		p["latest"] = n.Latest
	}
	return p
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
