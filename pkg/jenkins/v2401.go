package jenkins

import (
	"encoding/json"
	"fmt"
)

type Strategy2401 struct {
	client *Client
}

func newStrategy2401(client *Client) *Strategy2401 {
	return &Strategy2401{client: client}
}

func (s *Strategy2401) CreateJob(name string, xml []byte) error {
	path := fmt.Sprintf("/createItem?name=%s", name)
	req, err := s.client.Post(path, xml)
	if err != nil {
		return fmt.Errorf("failed to create job %s: %w", name, err)
	}
	_ = req
	return nil
}

func (s *Strategy2401) TriggerBuild(job string) error {
	path := fmt.Sprintf("/job/%s/build", job)
	_, err := s.client.Post(path, nil)
	if err != nil {
		return fmt.Errorf("failed to trigger build for %s: %w", job, err)
	}
	return nil
}

func (s *Strategy2401) GetBuildStatus(job string, number int64) (*BuildStatus, error) {
	path := fmt.Sprintf("/job/%s/%d/api/json", job, number)
	body, err := s.client.Get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get build status for %s#%d: %w", job, number, err)
	}

	var result struct {
		Number   int64  `json:"number"`
		Result   string `json:"result"`
		Building bool   `json:"building"`
		Duration int64  `json:"duration"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse build status: %w", err)
	}

	return &BuildStatus{
		Number:   result.Number,
		Result:   result.Result,
		Building: result.Building,
		Duration: result.Duration,
	}, nil
}

func (s *Strategy2401) GetBuildLog(job string, number int64) ([]byte, error) {
	path := fmt.Sprintf("/job/%s/%d/consoleText", job, number)
	body, err := s.client.Get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get build log for %s#%d: %w", job, number, err)
	}
	return body, nil
}

type listJobsResponse struct {
	Jobs []struct {
		Name  string `json:"name"`
		URL   string `json:"url"`
		Color string `json:"color"`
	} `json:"jobs"`
}

func (s *Strategy2401) ListJobs() ([]Job, error) {
	body, err := s.client.Get("/api/json?tree=jobs[name,url,color]")
	if err != nil {
		return nil, fmt.Errorf("failed to list jobs: %w", err)
	}

	var resp listJobsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse jobs list: %w", err)
	}

	jobs := make([]Job, len(resp.Jobs))
	for i, j := range resp.Jobs {
		jobs[i] = Job{
			Name:  j.Name,
			URL:   j.URL,
			Color: j.Color,
		}
	}
	return jobs, nil
}

func (s *Strategy2401) DeleteJob(job string) error {
	path := fmt.Sprintf("/job/%s/doDelete", job)
	_, err := s.client.Post(path, nil)
	if err != nil {
		return fmt.Errorf("failed to delete job %s: %w", job, err)
	}
	return nil
}

func (s *Strategy2401) BackupJob(job string) ([]byte, error) {
	path := fmt.Sprintf("/job/%s/config.xml", job)
	body, err := s.client.Get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to backup job %s: %w", job, err)
	}
	return body, nil
}

func (s *Strategy2401) RestoreJob(name string, xml []byte) error {
	return s.CreateJob(name, xml)
}

func (s *Strategy2401) CreateToken(username string, name string) (string, error) {
	path := fmt.Sprintf("/user/%s/descriptorByName/jenkins.security.ApiTokenProperty/generateToken", username)
	body, err := s.client.Post(path, []byte(fmt.Sprintf(`{"newTokenName":"%s"}`, name)))
	if err != nil {
		return "", fmt.Errorf("failed to create token for %s: %w", username, err)
	}

	var result struct {
		Data struct {
			TokenValue string `json:"tokenValue"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}

	return result.Data.TokenValue, nil
}
