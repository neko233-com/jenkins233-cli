//go:build integration

package jenkins

import (
	"os"
	"testing"
)

func skipIfNoJenkins(t *testing.T) (url, user, pass string) {
	t.Helper()
	url = os.Getenv("JENKINS_URL")
	user = os.Getenv("JENKINS_USER")
	pass = os.Getenv("JENKINS_PASS")
	if url == "" || user == "" || pass == "" {
		t.Skip("JENKINS_URL, JENKINS_USER, or JENKINS_PASS not set")
	}
	return
}

func TestIntegration_DetectVersion(t *testing.T) {
	url, user, pass := skipIfNoJenkins(t)

	client := NewClient(url, user, pass)
	info, err := client.DetectVersion()
	if err != nil {
		t.Fatalf("DetectVersion failed: %v", err)
	}
	if info.Version == "" {
		t.Error("version is empty")
	}
	t.Logf("Jenkins version: %s", info.Version)
}

func TestIntegration_ListJobs(t *testing.T) {
	url, user, pass := skipIfNoJenkins(t)

	client := NewClient(url, user, pass)
	info, err := client.DetectVersion()
	if err != nil {
		t.Fatalf("DetectVersion failed: %v", err)
	}
	s, err := NewStrategy(client, info.Version)
	if err != nil {
		t.Fatalf("NewStrategy failed: %v", err)
	}
	jobs, err := s.ListJobs()
	if err != nil {
		t.Fatalf("ListJobs failed: %v", err)
	}
	t.Logf("Found %d jobs", len(jobs))
}

func TestIntegration_BackupJob(t *testing.T) {
	url, user, pass := skipIfNoJenkins(t)

	client := NewClient(url, user, pass)
	info, err := client.DetectVersion()
	if err != nil {
		t.Fatalf("DetectVersion failed: %v", err)
	}
	s, err := NewStrategy(client, info.Version)
	if err != nil {
		t.Fatalf("NewStrategy failed: %v", err)
	}

	xml := []byte(`<?xml version='1.0' encoding='UTF-8'?>
<project>
  <description>test job</description>
  <keepDependencies>false</keepDependencies>
  <properties/>
  <scm class="hudson.scm.NullSCM"/>
  <canRoam>true</canRoam>
  <blockBuildWhenDownstreamBuilding>false</blockBuildWhenDownstreamBuilding>
  <blockBuildWhenUpstreamBuilding>false</blockBuildWhenUpstreamBuilding>
  <triggers/>
  <concurrentBuild>false</concurrentBuild>
  <builders/>
  <publishers/>
  <buildWrappers/>
</project>`)

	jobName := "integration-test-job"
	err = s.CreateJob(jobName, xml)
	if err != nil {
		t.Fatalf("CreateJob failed: %v", err)
	}
	defer s.DeleteJob(jobName)

	backup, err := s.BackupJob(jobName)
	if err != nil {
		t.Fatalf("BackupJob failed: %v", err)
	}
	if len(backup) == 0 {
		t.Error("backup is empty")
	}
	t.Logf("Backup size: %d bytes", len(backup))
}

func TestIntegration_CreateToken(t *testing.T) {
	url, user, pass := skipIfNoJenkins(t)

	client := NewClient(url, user, pass)
	info, err := client.DetectVersion()
	if err != nil {
		t.Fatalf("DetectVersion failed: %v", err)
	}
	s, err := NewStrategy(client, info.Version)
	if err != nil {
		t.Fatalf("NewStrategy failed: %v", err)
	}

	token, err := s.CreateToken(user, "test-token")
	if err != nil {
		t.Fatalf("CreateToken failed: %v", err)
	}
	if token == "" {
		t.Error("token is empty")
	}
	t.Logf("Token created: %s...", token[:min(8, len(token))])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
