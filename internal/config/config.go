package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Target string `yaml:"target"`

	RateLimit struct {
		RPS   int `yaml:"rps"`
		Burst int `yaml:"burst"`
	} `yaml:"rate_limit"`

	JWT struct {
		Enabled bool   `yaml:"enabled"`
		Secret  string `yaml:"secret"`
	} `yaml:"jwt"`

	Redis struct {
		Address string `yaml:"address"`
		Window  int    `yaml:"window_seconds"`
	} `yaml:"redis"`

	Anomaly struct {
		MaxBodySize      int      `yaml:"max_body_size"`
		BlockedUserAgent []string `yaml:"blocked_user_agents"`
		RequiredHeaders  []string `yaml:"required_headers"`
	} `yaml:"anomaly"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	return &cfg, err
}
