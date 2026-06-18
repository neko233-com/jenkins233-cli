package auth

import (
	"testing"

	"github.com/neko233-com/jenkins233-cli/pkg/config"
)

func TestLogin_EmptyURL(t *testing.T) {
	cfg := &config.Config{
		Jenkins: config.JenkinsConfig{
			Auth: config.AuthConfig{
				Username: "admin",
			},
		},
	}

	err := Login(cfg, "password")
	if err == nil {
		t.Fatal("expected error for empty URL")
	}
}

func TestLogin_EmptyUsername(t *testing.T) {
	cfg := &config.Config{
		Jenkins: config.JenkinsConfig{
			URL: "https://jenkins.example.com",
		},
	}

	err := Login(cfg, "password")
	if err == nil {
		t.Fatal("expected error for empty username")
	}
}

func TestVerify_EmptyURL(t *testing.T) {
	cfg := &config.Config{}

	_, err := Verify(cfg)
	if err == nil {
		t.Fatal("expected error for empty URL")
	}
}

func TestVerify_EmptyCredentials(t *testing.T) {
	cfg := &config.Config{
		Jenkins: config.JenkinsConfig{
			URL: "https://jenkins.example.com",
		},
	}

	_, err := Verify(cfg)
	if err == nil {
		t.Fatal("expected error for empty credentials")
	}
}

func TestVerify_MissingToken(t *testing.T) {
	cfg := &config.Config{
		Jenkins: config.JenkinsConfig{
			URL: "https://jenkins.example.com",
			Auth: config.AuthConfig{
				Username: "admin",
			},
		},
	}

	_, err := Verify(cfg)
	if err == nil {
		t.Fatal("expected error for missing token")
	}
}
