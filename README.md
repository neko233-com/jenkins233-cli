# jenkins233-cli

A stable, cross-version compatible Jenkins CLI that replaces the official Jenkins CLI.

## Installation

### Linux/macOS

```bash
curl -fsSL https://raw.githubusercontent.com/neko233-com/jenkins233-cli/main/scripts/install.sh | bash
```

### Windows

```powershell
irm https://raw.githubusercontent.com/neko233-com/jenkins233-cli/main/scripts/install.ps1 | iex
```

## Quick Start

```bash
# Initialize configuration
jenkins233 config init

# Login to Jenkins
jenkins233 auth login

# Check authentication status
jenkins233 auth status
```

## Commands

| Command | Description |
|---------|-------------|
| `jenkins233 auth login` | Login to Jenkins and create API token |
| `jenkins233 auth status` | Show current authentication status |
| `jenkins233 build trigger` | Trigger a build for a project |
| `jenkins233 build status` | Get build status |
| `jenkins233 build logs` | Get build console logs |
| `jenkins233 job list` | List all Jenkins jobs |
| `jenkins233 job delete` | Delete a Jenkins job |
| `jenkins233 backup export` | Export a Jenkins job configuration to XML |
| `jenkins233 backup import` | Import a Jenkins job from XML configuration |
| `jenkins233 config init` | Create a default configuration file |
| `jenkins233 config validate` | Validate the configuration file |
| `jenkins233 update` | Update to the latest version |

## Configuration

Configuration file is located at `~/.jenkins233/config.yaml` by default.

```yaml
jenkins:
  url: https://jenkins.example.com
  auth:
    method: token
    username: admin
    token: your-api-token

projects:
  - name: my-app
    job: my-app-build
    git: https://github.com/your-org/your-repo.git
```

## Version Compatibility

jenkins233-cli is compatible with Jenkins versions 2.x and above. It automatically detects the Jenkins server version and adapts its behavior accordingly.

## License

MIT