package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// GitHubConfig holds GitHub App credentials
type GitHubConfig struct {
	AppID           int    `yaml:"app_id"`
	WebhookSecret   string `yaml:"webhook_secret"`
	PrivateKeyPath  string `yaml:"private_key_path"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

// AuthConfig holds authentication credentials
type AuthConfig struct {
	Admin  []AuthUser `yaml:"admin"`
	Viewer []AuthUser `yaml:"viewer"`
}

// AuthUser represents a user credential
type AuthUser struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// ScoringConfig holds scoring rules
type ScoringConfig struct {
	MonitoringYAML struct {
		Points      int    `yaml:"points"`
		Description string `yaml:"description"`
	} `yaml:"monitoring_yaml"`
	Readme struct {
		Points      int    `yaml:"points"`
		Description string `yaml:"description"`
	} `yaml:"readme"`
	Kubernetes struct {
		Points      int    `yaml:"points"`
		Description string `yaml:"description"`
	} `yaml:"kubernetes"`
	Healthcheck struct {
		Points      int    `yaml:"points"`
		Description string `yaml:"description"`
	} `yaml:"healthcheck"`
}

// Config represents the entire application configuration
type Config struct {
	GitHub  GitHubConfig  `yaml:"github"`
	Server  ServerConfig  `yaml:"server"`
	Auth    AuthConfig    `yaml:"auth"`
	Scoring ScoringConfig `yaml:"scoring"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(configPath string) (*Config, error) {
	// Use os.Open for secure file path handling in Go 1.24
	file, err := os.Open(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var cfg Config
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}

	return &cfg, nil
}

// ReadPrivateKey reads the GitHub App private key from file
func ReadPrivateKey(keyPath string) ([]byte, error) {
	// Using os.ReadFile for secure file handling
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}
	return key, nil
}
