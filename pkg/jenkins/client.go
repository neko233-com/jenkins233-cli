package jenkins

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type Client struct {
	BaseURL    string
	Username   string
	Token      string
	HTTPClient *http.Client
}

type ServerInfo struct {
	Version   string
	UseCrumbs bool
}

func NewClient(baseURL, username, token string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Username:   username,
		Token:      token,
		HTTPClient: &http.Client{},
	}
}

func (c *Client) Get(path string) ([]byte, error) {
	fullURL := c.BaseURL + path

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.Username, c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (c *Client) Post(path string, body []byte) ([]byte, error) {
	fullURL := c.BaseURL + path

	req, err := http.NewRequest(http.MethodPost, fullURL, strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.Username, c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

type apiResponse struct {
	Version string `json:"version"`
}

func (c *Client) DetectVersion() (*ServerInfo, error) {
	body, err := c.Get("/api/json")
	if err != nil {
		return nil, fmt.Errorf("failed to detect version: %w", err)
	}

	var resp apiResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse version response: %w", err)
	}

	info := &ServerInfo{
		Version: resp.Version,
	}

	crumbsURL := c.BaseURL + "/crumbIssuer/api/json"
	crumbsReq, err := http.NewRequest(http.MethodGet, crumbsURL, nil)
	if err == nil {
		crumbsReq.SetBasicAuth(c.Username, c.Token)
		crumbsResp, err := c.HTTPClient.Do(crumbsReq)
		if err == nil {
			crumbsResp.Body.Close()
			info.UseCrumbs = crumbsResp.StatusCode == http.StatusOK
		}
	}

	return info, nil
}

func (c *Client) DetectVersionFromURL(rawURL string) (*ServerInfo, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	info := &ServerInfo{
		Version: parsed.Query().Get("version"),
	}

	return info, nil
}
