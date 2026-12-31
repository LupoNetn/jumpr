package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/luponetn/jumpr/internal/logger"
)

type Config struct {
	AppEnv                  string
	Port                    string
	DatabaseURL             string
	JWTAccessSecret         string
	JWTRefreshSecret        string
	GithubClientID          string
	GithubClientSecret      string
	GithubRedirectURI       string
	GithubAppID             string
	GithubAppSlug           string
	GithubAppClientID       string
	GithubAppClientSecret   string
	GithubAppPrivateKeyPath string
	GithubAppPrivateKey     string
	GithubAppWebhookSecret  string
	FrontendURL             string
	CORSOrigins             []string

	// Deployment worker (in-process channel queue for now).
	DeployWorkerCount  int
	DeployQueueSize    int
	DeployBuildTimeout time.Duration
	DeployStartTimeout time.Duration
	DeployReleasesDir  string
}

func (c *Config) IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), "production")
}

// LoadEnv loads environment variables from .env (if present) and builds Config.
func LoadEnv() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		logger.Warn("no .env file loaded, using system environment", "err", err)
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	cfg := &Config{
		AppEnv:                  ExtractEnv("APP_ENV", "development"),
		Port:                    ExtractEnv("PORT", "6060"),
		DatabaseURL:             dbURL,
		GithubRedirectURI:       ExtractEnv("GITHUB_REDIRECT_URI", "http://localhost:6060/api/v1/auth/github/callback"),
		GithubAppID:             strings.TrimSpace(os.Getenv("GITHUB_APP_ID")),
		GithubAppSlug:           strings.TrimSpace(os.Getenv("GITHUB_APP_SLUG")),
		GithubAppPrivateKeyPath: strings.TrimSpace(os.Getenv("GITHUB_APP_PRIVATE_KEY_PATH")),
		GithubAppClientID:       strings.TrimSpace(os.Getenv("GITHUB_APP_CLIENT_ID")),
		GithubAppClientSecret:   strings.TrimSpace(os.Getenv("GITHUB_APP_CLIENT_SECRET")),
		GithubAppPrivateKey:     strings.TrimSpace(os.Getenv("GITHUB_APP_PRIVATE_KEY")),
		GithubAppWebhookSecret:  strings.TrimSpace(os.Getenv("GITHUB_APP_WEBHOOK_SECRET")),
		FrontendURL:             ExtractEnv("FRONTEND_URL", "http://localhost:3000"),
		CORSOrigins:             splitCSV(ExtractEnv("CORS_ORIGINS", "http://localhost:3000")),
	}

	secrets := []struct {
		key string
		dst *string
	}{
		{"JWT_ACCESS_SECRET", &cfg.JWTAccessSecret},
		{"JWT_REFRESH_SECRET", &cfg.JWTRefreshSecret},
		{"GITHUB_CLIENT_ID", &cfg.GithubClientID},
		{"GITHUB_CLIENT_SECRET", &cfg.GithubClientSecret},
	}
	for _, secret := range secrets {
		val, err := extractSecret(secret.key, cfg.IsProduction(), secret.key == "JWT_ACCESS_SECRET" || secret.key == "JWT_REFRESH_SECRET")
		if err != nil {
			return nil, err
		}
		*secret.dst = val
	}

	// The GitHub App private key may come from a file or an env var; require
	// one of them in production. App client/webhook secrets are loaded above
	// but not required until the features using them (webhooks) land.
	if cfg.IsProduction() && cfg.GithubAppPrivateKey == "" && cfg.GithubAppPrivateKeyPath == "" {
		return nil, fmt.Errorf("GITHUB_APP_PRIVATE_KEY or GITHUB_APP_PRIVATE_KEY_PATH is required in production")
	}

	if err := cfg.loadDeployConfig(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadDeployConfig reads the deployment worker settings. Every value has a
// default so a fresh checkout deploys without extra setup; an invalid value
// fails startup instead of silently running with a surprise limit.
func (c *Config) loadDeployConfig() error {
	var err error
	if c.DeployWorkerCount, err = extractPositiveInt("JUMPR_WORKER_COUNT", 2); err != nil {
		return err
	}
	if c.DeployQueueSize, err = extractPositiveInt("JUMPR_QUEUE_SIZE", 64); err != nil {
		return err
	}
	if c.DeployBuildTimeout, err = extractPositiveDuration("JUMPR_BUILD_TIMEOUT", 10*time.Minute); err != nil {
		return err
	}
	if c.DeployStartTimeout, err = extractPositiveDuration("JUMPR_START_TIMEOUT", 60*time.Second); err != nil {
		return err
	}
	c.DeployReleasesDir = strings.TrimSpace(os.Getenv("JUMPR_RELEASES_DIR"))
	if c.DeployReleasesDir == "" {
		c.DeployReleasesDir = "./releases"
	}
	return nil
}

func extractPositiveInt(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return val, nil
}

func extractPositiveDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := time.ParseDuration(raw)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 10m or 60s", key)
	}
	return val, nil
}

// extractSecret never logs the secret value. In production a missing secret
// fails startup; in development a clearly-marked dev fallback is used.
func extractSecret(key string, production, allowDevFallback bool) (string, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val != "" {
		return val, nil
	}
	if production {
		return "", fmt.Errorf("%s is required in production", key)
	}
	if !allowDevFallback {
		logger.Warn("secret env var missing", "key", key)
		return "", nil
	}
	logger.Warn("secret env var missing, using development fallback", "key", key)
	return "dev-only-" + strings.ToLower(key), nil
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// ExtractEnv reads an environment variable and returns fallback if empty or whitespace.
// The fallback value is not logged, so this stays safe for any caller.
func ExtractEnv(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		logger.Warn("env var missing, using fallback", "key", key)
		return fallback
	}

	return val
}
