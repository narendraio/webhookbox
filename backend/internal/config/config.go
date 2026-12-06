// Package config loads service configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds settings for all services. Each service validates the subset it uses.
type Config struct {
	Env       string // "development" or "production"
	LogLevel  string
	LogFormat string // "json" or "text"

	DatabaseURL string
	RedisURL    string

	APIAddr         string
	IngestAddr      string
	WorkerAddr      string // health endpoint for the worker
	TrustedProxies  []string
	DashboardOrigin string
	IngestPublicURL string

	JWTSecret         string
	SessionTTL        time.Duration
	CookieSecure      bool
	AllowRegistration bool
	MigrateOnStart    bool

	IngestMaxBodyBytes   int64
	IngestRateLimitRPS   float64
	IngestRateLimitBurst int
	IngestIPRateLimitRPS float64

	DefaultRetentionDays       int
	ReplayAllowPrivateNetworks bool // also applies to alert deliveries (OUTBOUND_ALLOW_PRIVATE_NETWORKS)
	AlertInterval              time.Duration
	SMTPHost                   string
	SMTPPort                   int
	SMTPUsername               string
	SMTPPassword               string
	SMTPFrom                   string
	ReplayTimeout              time.Duration
	WorkerConcurrency          int
}

// Load reads configuration from the environment, applying defaults.
func Load() (*Config, error) {
	var errs []error
	c := &Config{
		Env:       getString("APP_ENV", "development"),
		LogLevel:  getString("LOG_LEVEL", "info"),
		LogFormat: getString("LOG_FORMAT", "json"),

		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    getString("REDIS_URL", "redis://localhost:6379/0"),

		APIAddr:         getString("API_ADDR", ":8080"),
		IngestAddr:      getString("INGEST_ADDR", ":8081"),
		WorkerAddr:      getString("WORKER_ADDR", ":8082"),
		TrustedProxies:  getList("TRUSTED_PROXIES"),
		DashboardOrigin: strings.TrimRight(getString("DASHBOARD_ORIGIN", "http://localhost:3000"), "/"),
		IngestPublicURL: strings.TrimRight(getString("INGEST_PUBLIC_URL", "http://localhost:8081"), "/"),

		JWTSecret: os.Getenv("JWT_SECRET"),
	}
	c.SessionTTL = getDuration("SESSION_TTL", 7*24*time.Hour, &errs)
	c.CookieSecure = getBool("COOKIE_SECURE", false, &errs)
	c.AllowRegistration = getBool("ALLOW_REGISTRATION", true, &errs)
	c.MigrateOnStart = getBool("MIGRATE_ON_START", true, &errs)
	c.IngestMaxBodyBytes = int64(getInt("INGEST_MAX_BODY_BYTES", 1<<20, &errs))
	c.IngestRateLimitRPS = getFloat("INGEST_RATE_LIMIT_RPS", 50, &errs)
	c.IngestRateLimitBurst = getInt("INGEST_RATE_LIMIT_BURST", 100, &errs)
	c.IngestIPRateLimitRPS = getFloat("INGEST_IP_RATE_LIMIT_RPS", 100, &errs)
	c.DefaultRetentionDays = getInt("DEFAULT_RETENTION_DAYS", 7, &errs)
	c.ReplayAllowPrivateNetworks = getBool("OUTBOUND_ALLOW_PRIVATE_NETWORKS",
		getBool("REPLAY_ALLOW_PRIVATE_NETWORKS", false, &errs), &errs)
	c.AlertInterval = getDuration("ALERT_INTERVAL", 15*time.Second, &errs)
	c.SMTPHost = getString("SMTP_HOST", "")
	c.SMTPPort = getInt("SMTP_PORT", 587, &errs)
	c.SMTPUsername = getString("SMTP_USERNAME", "")
	c.SMTPPassword = os.Getenv("SMTP_PASSWORD")
	c.SMTPFrom = getString("SMTP_FROM", "")
	c.ReplayTimeout = getDuration("REPLAY_TIMEOUT", 15*time.Second, &errs)
	c.WorkerConcurrency = getInt("WORKER_CONCURRENCY", 4, &errs)

	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.IngestMaxBodyBytes <= 0 {
		errs = append(errs, errors.New("INGEST_MAX_BODY_BYTES must be positive"))
	}
	if c.DefaultRetentionDays < 1 || c.DefaultRetentionDays > 365 {
		errs = append(errs, errors.New("DEFAULT_RETENTION_DAYS must be between 1 and 365"))
	}
	return c, errors.Join(errs...)
}

// ValidateAPI checks settings only the API needs.
func (c *Config) ValidateAPI() error {
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	return nil
}

// IsProduction reports whether APP_ENV is production.
func (c *Config) IsProduction() bool { return c.Env == "production" }

func getString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func getList(key string) []string {
	v := os.Getenv(key)
	if strings.TrimSpace(v) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getInt(key string, def int, errs *[]error) int {
	v := getString(key, "")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return n
}

func getFloat(key string, def float64, errs *[]error) float64 {
	v := getString(key, "")
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return n
}

func getBool(key string, def bool, errs *[]error) bool {
	v := getString(key, "")
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return b
}

func getDuration(key string, def time.Duration, errs *[]error) time.Duration {
	v := getString(key, "")
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return d
}
