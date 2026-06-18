//go:build integration

package auth

import (
	"os"
	"testing"

	"github.com/neko233-com/jenkins233-cli/pkg/config"
)

func TestIntegration_Login(t *testing.T) {
	url := os.Getenv("JENKINS_URL")
	user := os.Getenv("JENKINS_USER")
	pass := os.Getenv("JENKINS_PASS")
	if url == "" || user == "" || pass == "" {
		t.Skip("JENKINS_URL, JENKINS_USER, or JENKINS_PASS not set")
	}

	cfg := &config.Config{
		Jenkins: config.JenkinsConfig{
			URL: url,
			Auth: config.AuthConfig{
				Method:   "auto",
				Username: user,
			},
		},
	}

	err := Login(cfg, pass)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if cfg.Jenkins.Auth.Token == "" {
		t.Error("token not set after login")
	}
	t.Log("Login successful, token obtained")
}
