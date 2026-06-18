# AGENTS.md

## Agent Guide for jenkins233-cli

This file provides a quick reference for AI agents working with this codebase.

### Project Overview

jenkins233-cli is a Go-based CLI tool that provides a stable, cross-version compatible interface to Jenkins servers. It replaces the official Jenkins CLI with improved reliability and feature support.

### Architecture

- `cmd/jenkins233/` - Main CLI entry point and command definitions
- `internal/version/` - Version information (set via ldflags during build)
- `pkg/config/` - Configuration management
- `pkg/jenkins/` - Jenkins API client and strategy pattern for version compatibility
- `pkg/auth/` - Authentication handling

### Commands Reference

| Command | File | Description |
|---------|------|-------------|
| `auth login` | `cmd/jenkins233/auth.go` | Login and create API token |
| `auth status` | `cmd/jenkins233/auth.go` | Check auth status |
| `build trigger` | `cmd/jenkins233/build.go` | Trigger a build |
| `build status` | `cmd/jenkins233/build.go` | Get build status |
| `build logs` | `cmd/jenkins233/build.go` | Get console logs |
| `job list` | `cmd/jenkins233/job.go` | List jobs |
| `job delete` | `cmd/jenkins233/job.go` | Delete a job |
| `backup export` | `cmd/jenkins233/backup.go` | Export job to XML |
| `backup import` | `cmd/jenkins233/backup.go` | Import job from XML |
| `config init` | `cmd/jenkins233/config.go` | Create default config |
| `config validate` | `cmd/jenkins233/config.go` | Validate config |

### Build & Release

- Build: `go build -ldflags "-X .../version.Version=..." -o jenkins233 ./cmd/jenkins233`
- Release: Uses goreleaser (see `.goreleaser.yaml`)
- Install scripts: `scripts/install.sh` (Linux/macOS), `scripts/install.ps1` (Windows)

### Configuration

Config file: `~/.jenkins233/config.yaml`

Key fields:
- `jenkins.url` - Jenkins server URL (required)
- `jenkins.auth.username` - Username (required)
- `jenkins.auth.token` - API token (required for most operations)
- `projects[]` - Project definitions with name, job, and git URL