package config

import (
	"fmt"
	"net/url"
	"os"
	"time"
)

type Config struct {
	HTTPAddr       string
	StoreURL       string
	AnalyzeURL     string
	StoreTimeout   time.Duration
	AnalyzeTimeout time.Duration
	APIDir         string
	TemplatesDir   string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:       env("HTTP_ADDR", ":8080"),
		StoreURL:       env("STORE_URL", "http://store:8080"),
		AnalyzeURL:     env("ANALYZE_URL", "http://analyze:8080"),
		APIDir:         env("API_DIR", "api"),
		TemplatesDir:   env("TEMPLATES_DIR", "internal/gateway/templates"),
		StoreTimeout:   10 * time.Second,
		AnalyzeTimeout: 30 * time.Second,
	}
	for name, address := range map[string]string{"STORE_URL": cfg.StoreURL, "ANALYZE_URL": cfg.AnalyzeURL} {
		parsed, err := url.Parse(address)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return Config{}, fmt.Errorf("%s должен быть HTTP-адресом сервиса", name)
		}
	}
	if value := os.Getenv("STORE_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return Config{}, fmt.Errorf("STORE_TIMEOUT должен быть положительной длительностью")
		}
		cfg.StoreTimeout = timeout
	}
	if value := os.Getenv("ANALYZE_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return Config{}, fmt.Errorf("ANALYZE_TIMEOUT должен быть положительной длительностью")
		}
		cfg.AnalyzeTimeout = timeout
	}
	return cfg, nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
