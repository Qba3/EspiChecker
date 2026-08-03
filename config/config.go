package config

import (
	"encoding/json"
	"os"

	"EspiChecker/model"
)

type Config struct {
	ReportsWebhookURLs   []string        `json:"reports_webhook_urls"`
	HealthWebhookURLs    []string        `json:"health_webhook_urls"`
	CheckIntervalSeconds int             `json:"check_interval_seconds"`
	DBFile               string          `json:"db_file"`
	Companies            []model.Company `json:"companies"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config

	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
