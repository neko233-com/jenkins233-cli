package jenkins

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDetectVersion(t *testing.T) {
	serverInfo := apiResponse{Version: "2.401.3"}
	serverJSON, _ := json.Marshal(serverInfo)

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/json" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(serverJSON)
			return
		}
		if r.URL.Path == "/crumbIssuer/api/json" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "admin", "token123")

	info, err := client.DetectVersion()
	if err != nil {
		t.Fatalf("DetectVersion failed: %v", err)
	}

	if info.Version != "2.401.3" {
		t.Errorf("expected version '2.401.3', got '%s'", info.Version)
	}

	if info.UseCrumbs {
		t.Error("expected UseCrumbs to be false")
	}
}

func TestDetectVersionWithCrumbs(t *testing.T) {
	serverInfo := apiResponse{Version: "2.426.2"}
	serverJSON, _ := json.Marshal(serverInfo)

	crumbsResponse := map[string]string{"crumb": "abc123"}
	crumbsJSON, _ := json.Marshal(crumbsResponse)

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/json" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(serverJSON)
			return
		}
		if r.URL.Path == "/crumbIssuer/api/json" {
			w.Header().Set("Content-Type", "application/json")
			w.Write(crumbsJSON)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "admin", "token123")

	info, err := client.DetectVersion()
	if err != nil {
		t.Fatalf("DetectVersion failed: %v", err)
	}

	if info.Version != "2.426.2" {
		t.Errorf("expected version '2.426.2', got '%s'", info.Version)
	}

	if !info.UseCrumbs {
		t.Error("expected UseCrumbs to be true")
	}
}

func TestGetBasicAuth(t *testing.T) {
	var capturedAuth string

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "testuser", "testpass123")

	_, err := client.Get("/test")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	expectedAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("testuser:testpass123"))
	if capturedAuth != expectedAuth {
		t.Errorf("expected auth '%s', got '%s'", expectedAuth, capturedAuth)
	}
}

func TestPostContentType(t *testing.T) {
	var capturedContentType string

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedContentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "admin", "token")

	_, err := client.Post("/test", []byte(`{"key":"value"}`))
	if err != nil {
		t.Fatalf("Post failed: %v", err)
	}

	if capturedContentType != "application/json" {
		t.Errorf("expected content type 'application/json', got '%s'", capturedContentType)
	}
}
