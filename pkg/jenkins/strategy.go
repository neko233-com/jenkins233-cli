package jenkins

import (
	"fmt"
	"strconv"
	"strings"
)

type BuildStatus struct {
	Number   int64
	Result   string
	Building bool
	Duration int64
}

type Job struct {
	Name  string
	URL   string
	Color string
}

type Strategy interface {
	CreateJob(name string, xml []byte) error
	TriggerBuild(job string) error
	GetBuildStatus(job string, number int64) (*BuildStatus, error)
	GetBuildLog(job string, number int64) ([]byte, error)
	ListJobs() ([]Job, error)
	DeleteJob(job string) error
	BackupJob(job string) ([]byte, error)
	RestoreJob(name string, xml []byte) error
	CreateToken(username string, name string) (string, error)
}

func NewStrategy(client *Client, version string) (Strategy, error) {
	major, minor, err := parseVersion(version)
	if err != nil {
		return newStrategy2401(client), nil
	}

	if major == 2 && minor >= 401 {
		return newStrategy2401(client), nil
	}

	return newStrategy2401(client), nil
}

func parseVersion(version string) (int, int, error) {
	version = strings.TrimPrefix(version, "v")
	version = strings.TrimSpace(version)

	if version == "" {
		return 0, 0, fmt.Errorf("empty version string")
	}

	parts := strings.SplitN(version, ".", 3)
	if len(parts) < 2 {
		return 0, 0, fmt.Errorf("version must have at least major.minor: %s", version)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid major version %q: %w", parts[0], err)
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid minor version %q: %w", parts[1], err)
	}

	return major, minor, nil
}
