package config

import (
	"errors"
	"net/url"
	"os"
	"time"
)

type Config struct {
	HTTPAddr       string
	StoreURL       string
	StoreTimeout   time.Duration
	RequestTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:       os.Getenv("HTTP_ADDR"),
		StoreURL:       os.Getenv("STORE_URL"),
		StoreTimeout:   10 * time.Second,
		RequestTimeout: 20 * time.Second,
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	if cfg.StoreURL == "" {
		cfg.StoreURL = "http://store:8080"
	}
	address, err := url.Parse(cfg.StoreURL)
	if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" || address.RawQuery != "" || address.Fragment != "" {
		return Config{}, errors.New("STORE_URL должен быть HTTP-адресом сервиса Store")
	}
	if value := os.Getenv("STORE_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return Config{}, errors.New("STORE_TIMEOUT должен быть положительной длительностью")
		}
		cfg.StoreTimeout = timeout
	}
	if value := os.Getenv("REQUEST_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return Config{}, errors.New("REQUEST_TIMEOUT должен быть положительной длительностью")
		}
		cfg.RequestTimeout = timeout
	}
	return cfg, nil
}
