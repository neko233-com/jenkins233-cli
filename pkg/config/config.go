package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Jenkins  JenkinsConfig   `yaml:"jenkins"`
	Projects []ProjectConfig `yaml:"projects"`
}

type JenkinsConfig struct {
	URL  string    `yaml:"url"`
	Auth AuthConfig `yaml:"auth"`
}

type AuthConfig struct {
	Method   string `yaml:"method"`
	Username string `yaml:"username"`
	Token    string `yaml:"token"`
	Password string `yaml:"password"`
}

type ProjectConfig struct {
	Name     string         `yaml:"name"`
	Job      string         `yaml:"job"`
	Git      string         `yaml:"git"`
	Pipeline PipelineConfig `yaml:"pipeline"`
}

type PipelineConfig struct {
	Build BuildStep   `yaml:"build"`
	Post  PostConfig  `yaml:"post"`
}

type BuildStep struct {
	Script string `yaml:"script"`
}

type PostConfig struct {
	Deploy []DeployStep `yaml:"deploy"`
}

type DeployStep struct {
	Target string `yaml:"target"`
	Script string `yaml:"script"`
}

func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".jenkins233", "config.yaml")
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

func Save(cfg *Config, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}
