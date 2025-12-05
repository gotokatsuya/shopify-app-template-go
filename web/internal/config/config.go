package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	ShopifyAPIKey     string
	ShopifyAPISecret  string
	ShopifyScopes     []string
	AppURL            string
	CustomDomain      []string
	BillingEnabled    bool
	BillingPlanName   string
	BillingPrice      float64
	BillingTrialDays  int
	BillingReturnPath string
	Environment       string
	Port              string
}

func (c Config) IsEnvDev() bool {
	return c.Environment == "development"
}

// Load reads configuration from environment variables.
// TODO: add validation for required values and provide defaults where appropriate.
func Load() (*Config, error) {
	cfg := &Config{
		ShopifyAPIKey:     os.Getenv("SHOPIFY_API_KEY"),
		ShopifyAPISecret:  os.Getenv("SHOPIFY_API_SECRET"),
		ShopifyScopes:     splitAndTrim(os.Getenv("SCOPES")),
		AppURL:            os.Getenv("HOST"),
		CustomDomain:      splitAndTrim(os.Getenv("SHOP_CUSTOM_DOMAIN")),
		BillingEnabled:    strings.ToLower(os.Getenv("BILLING_ENABLED")) == "true",
		BillingPlanName:   os.Getenv("BILLING_PLAN_NAME"),
		BillingPrice:      parseFloatOrDefault(os.Getenv("BILLING_PRICE"), 5.0),
		BillingTrialDays:  parseIntOrDefault(os.Getenv("BILLING_TRIAL_DAYS"), 0),
		BillingReturnPath: defaultIfEmpty(os.Getenv("BILLING_RETURN_PATH"), "/"),
		Environment:       os.Getenv("APP_ENV"),
		Port:              os.Getenv("BACKEND_PORT"),
	}

	if cfg.ShopifyAPIKey == "" || cfg.ShopifyAPISecret == "" || cfg.AppURL == "" {
		return nil, fmt.Errorf("missing required env vars: SHOPIFY_API_KEY, SHOPIFY_API_SECRET, HOST")
	}
	if cfg.Port == "" {
		cfg.Port = "80"
	}

	return cfg, nil
}

func splitAndTrim(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseFloatOrDefault(val string, def float64) float64 {
	if val == "" {
		return def
	}
	if f, err := strconv.ParseFloat(val, 64); err == nil {
		return f
	}
	return def
}

func parseIntOrDefault(val string, def int) int {
	if val == "" {
		return def
	}
	if i, err := strconv.Atoi(val); err == nil {
		return i
	}
	return def
}

func defaultIfEmpty(val string, def string) string {
	if val == "" {
		return def
	}
	return val
}
