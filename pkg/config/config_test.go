package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	yamlContent := `
jenkins:
  url: https://jenkins.example.com
  auth:
    method: token
    username: admin
    token: abc123
    password: ""
projects:
  - name: my-app
    job: my-app-build
    git: https://github.com/user/repo.git
    pipeline:
      build:
        script: make build
      post:
        deploy:
          - target: production
            script: make deploy-prod
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	if err := os.WriteFile(configPath, []byte(yamlContent), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.Jenkins.URL != "https://jenkins.example.com" {
		t.Errorf("expected Jenkins.URL to be 'https://jenkins.example.com', got '%s'", cfg.Jenkins.URL)
	}

	if cfg.Jenkins.Auth.Method != "token" {
		t.Errorf("expected Auth.Method to be 'token', got '%s'", cfg.Jenkins.Auth.Method)
	}

	if cfg.Jenkins.Auth.Username != "admin" {
		t.Errorf("expected Auth.Username to be 'admin', got '%s'", cfg.Jenkins.Auth.Username)
	}

	if cfg.Jenkins.Auth.Token != "abc123" {
		t.Errorf("expected Auth.Token to be 'abc123', got '%s'", cfg.Jenkins.Auth.Token)
	}

	if len(cfg.Projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(cfg.Projects))
	}

	project := cfg.Projects[0]
	if project.Name != "my-app" {
		t.Errorf("expected project.Name to be 'my-app', got '%s'", project.Name)
	}

	if project.Job != "my-app-build" {
		t.Errorf("expected project.Job to be 'my-app-build', got '%s'", project.Job)
	}

	if project.Git != "https://github.com/user/repo.git" {
		t.Errorf("expected project.Git to be 'https://github.com/user/repo.git', got '%s'", project.Git)
	}

	if project.Pipeline.Build.Script != "make build" {
		t.Errorf("expected Build.Script to be 'make build', got '%s'", project.Pipeline.Build.Script)
	}

	if len(project.Pipeline.Post.Deploy) != 1 {
		t.Fatalf("expected 1 deploy step, got %d", len(project.Pipeline.Post.Deploy))
	}

	deploy := project.Pipeline.Post.Deploy[0]
	if deploy.Target != "production" {
		t.Errorf("expected Deploy.Target to be 'production', got '%s'", deploy.Target)
	}

	if deploy.Script != "make deploy-prod" {
		t.Errorf("expected Deploy.Script to be 'make deploy-prod', got '%s'", deploy.Script)
	}
}

func TestSaveConfig(t *testing.T) {
	cfg := &Config{
		Jenkins: JenkinsConfig{
			URL: "https://jenkins.example.com",
			Auth: AuthConfig{
				Method:   "token",
				Username: "admin",
				Token:    "secret123",
			},
		},
		Projects: []ProjectConfig{
			{
				Name: "my-app",
				Job:  "my-app-build",
				Git:  "https://github.com/user/repo.git",
				Pipeline: PipelineConfig{
					Build: BuildStep{
						Script: "make build",
					},
					Post: PostConfig{
						Deploy: []DeployStep{
							{
								Target: "production",
								Script: "make deploy-prod",
							},
						},
					},
				},
			},
		},
	}

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	if err := Save(cfg, configPath); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Jenkins.URL != cfg.Jenkins.URL {
		t.Errorf("expected Jenkins.URL to be '%s', got '%s'", cfg.Jenkins.URL, loaded.Jenkins.URL)
	}

	if loaded.Jenkins.Auth.Token != cfg.Jenkins.Auth.Token {
		t.Errorf("expected Auth.Token to be '%s', got '%s'", cfg.Jenkins.Auth.Token, loaded.Jenkins.Auth.Token)
	}

	if len(loaded.Projects) != len(cfg.Projects) {
		t.Fatalf("expected %d projects, got %d", len(cfg.Projects), len(loaded.Projects))
	}

	if loaded.Projects[0].Name != cfg.Projects[0].Name {
		t.Errorf("expected project.Name to be '%s', got '%s'", cfg.Projects[0].Name, loaded.Projects[0].Name)
	}
}
