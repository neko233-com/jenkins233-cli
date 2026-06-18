package jenkins

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStrategy2401_TriggerBuild(t *testing.T) {
	var capturedMethod string
	var capturedPath string

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedMethod = r.Method
		capturedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "admin", "token")
	strategy := newStrategy2401(client)

	err := strategy.TriggerBuild("my-job")
	if err != nil {
		t.Fatalf("TriggerBuild failed: %v", err)
	}

	if capturedMethod != http.MethodPost {
		t.Errorf("expected POST method, got %s", capturedMethod)
	}
	if capturedPath != "/job/my-job/build" {
		t.Errorf("expected path /job/my-job/build, got %s", capturedPath)
	}
}

func TestStrategy2401_ListJobs(t *testing.T) {
	jobsResponse := listJobsResponse{
		Jobs: []struct {
			Name  string `json:"name"`
			URL   string `json:"url"`
			Color string `json:"color"`
		}{
			{Name: "job-a", URL: "http://jenkins/job/job-a/", Color: "blue"},
			{Name: "job-b", URL: "http://jenkins/job/job-b/", Color: "red"},
		},
	}
	respJSON, _ := json.Marshal(jobsResponse)

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/json" && r.URL.RawQuery == "tree=jobs[name,url,color]" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(respJSON)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "admin", "token")
	strategy := newStrategy2401(client)

	jobs, err := strategy.ListJobs()
	if err != nil {
		t.Fatalf("ListJobs failed: %v", err)
	}

	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0].Name != "job-a" || jobs[0].Color != "blue" {
		t.Errorf("unexpected first job: %+v", jobs[0])
	}
	if jobs[1].Name != "job-b" || jobs[1].Color != "red" {
		t.Errorf("unexpected second job: %+v", jobs[1])
	}
}

func TestStrategy2401_BackupJob(t *testing.T) {
	configXML := `<project><description>Test</description></project>`

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/job/test-job/config.xml" && r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(configXML))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "admin", "token")
	strategy := newStrategy2401(client)

	xml, err := strategy.BackupJob("test-job")
	if err != nil {
		t.Fatalf("BackupJob failed: %v", err)
	}

	if string(xml) != configXML {
		t.Errorf("expected config XML %q, got %q", configXML, string(xml))
	}
}

func TestNewStrategy_Versions(t *testing.T) {
	tests := []struct {
		version    string
		expectType string
	}{
		{"2.401.3", "*Strategy2401"},
		{"2.426.2", "*Strategy2401"},
		{"2.500.0", "*Strategy2401"},
		{"2.399.0", "*Strategy2401"},
		{"unknown", "*Strategy2401"},
		{"", "*Strategy2401"},
	}

	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			client := NewClient("http://localhost", "admin", "token")
			strategy, err := NewStrategy(client, tt.version)
			if err != nil {
				t.Fatalf("NewStrategy failed for version %q: %v", tt.version, err)
			}

			switch strategy.(type) {
			case *Strategy2401:
				if tt.expectType != "*Strategy2401" {
					t.Errorf("expected %s, got *Strategy2401", tt.expectType)
				}
			default:
				t.Errorf("unexpected strategy type: %T", strategy)
			}
		})
	}
}

func TestStrategy2401_CreateToken(t *testing.T) {
	tokenResponse := map[string]interface{}{
		"data": map[string]string{
			"tokenValue": "abc123token",
		},
	}
	respJSON, _ := json.Marshal(tokenResponse)

	var capturedBody string

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/descriptorByName/jenkins.security.ApiTokenProperty/generateToken") {
			body, _ := io.ReadAll(r.Body)
			capturedBody = string(body)
			w.Header().Set("Content-Type", "application/json")
			w.Write(respJSON)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "admin", "token")
	strategy := newStrategy2401(client)

	token, err := strategy.CreateToken("admin", "my-token")
	if err != nil {
		t.Fatalf("CreateToken failed: %v", err)
	}

	if token != "abc123token" {
		t.Errorf("expected token 'abc123token', got '%s'", token)
	}

	if !strings.Contains(capturedBody, "my-token") {
		t.Errorf("expected request body to contain token name, got: %s", capturedBody)
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct {
		input   string
		major   int
		minor   int
		wantErr bool
	}{
		{"2.401.3", 2, 401, false},
		{"v2.426.2", 2, 426, false},
		{"2.399", 2, 399, false},
		{"", 0, 0, true},
		{"abc", 0, 0, true},
		{"2", 0, 0, true},
		{"2.x.3", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			major, minor, err := parseVersion(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for input %q, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tt.input, err)
			}
			if major != tt.major || minor != tt.minor {
				t.Errorf("parseVersion(%q) = (%d, %d), want (%d, %d)", tt.input, major, minor, tt.major, tt.minor)
			}
		})
	}
}
