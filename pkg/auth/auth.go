package auth

import (
	"fmt"

	"github.com/neko233-com/jenkins233-cli/pkg/config"
	"github.com/neko233-com/jenkins233-cli/pkg/jenkins"
)

const tokenName = "jenkins233-cli"

func Login(cfg *config.Config, password string) error {
	if cfg.Jenkins.URL == "" {
		return fmt.Errorf("jenkins URL not configured")
	}
	if cfg.Jenkins.Auth.Username == "" {
		return fmt.Errorf("username not configured")
	}

	client := jenkins.NewClient(cfg.Jenkins.URL, cfg.Jenkins.Auth.Username, password)

	info, err := client.DetectVersion()
	if err != nil {
		return fmt.Errorf("failed to connect to Jenkins: %w", err)
	}

	strategy, err := jenkins.NewStrategy(client, info.Version)
	if err != nil {
		return fmt.Errorf("failed to create strategy: %w", err)
	}

	token, err := strategy.CreateToken(cfg.Jenkins.Auth.Username, tokenName)
	if err != nil {
		return fmt.Errorf("failed to create API token: %w", err)
	}

	cfg.Jenkins.Auth.Method = "token"
	cfg.Jenkins.Auth.Token = token
	cfg.Jenkins.Auth.Password = ""

	return nil
}

func Verify(cfg *config.Config) (*jenkins.ServerInfo, error) {
	if cfg.Jenkins.URL == "" {
		return nil, fmt.Errorf("jenkins URL not configured")
	}
	if cfg.Jenkins.Auth.Username == "" || cfg.Jenkins.Auth.Token == "" {
		return nil, fmt.Errorf("auth credentials not configured")
	}

	client := jenkins.NewClient(cfg.Jenkins.URL, cfg.Jenkins.Auth.Username, cfg.Jenkins.Auth.Token)
	return client.DetectVersion()
}
