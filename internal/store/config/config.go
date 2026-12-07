package config

import (
	"errors"
	"os"
	"time"
)

type Config struct {
	HTTPAddr       string
	ArtifactsDir   string
	RequestTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:       os.Getenv("HTTP_ADDR"),
		ArtifactsDir:   os.Getenv("ARTIFACTS_DIR"),
		RequestTimeout: 5 * time.Second,
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	if cfg.ArtifactsDir == "" {
		cfg.ArtifactsDir = "/data/artifacts"
	}

	if value := os.Getenv("REQUEST_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return Config{}, errors.New("REQUEST_TIMEOUT должен быть положительной длительностью, например 5s")
		}
		cfg.RequestTimeout = timeout
	}
	return cfg, nil
}
