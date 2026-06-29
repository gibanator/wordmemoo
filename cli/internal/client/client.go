package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const UserIDHeader = "X-User-ID"

type Client struct {
	baseURL    string
	userID     string
	httpClient *http.Client
}

type Health struct {
	HTTPStatus         int
	Status             string
	DatabaseConfigured bool
}

func New(baseURL, userID string, httpClient *http.Client) (*Client, error) {
	normalized, err := NormalizeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("user ID is required")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}

	return &Client{
		baseURL:    normalized,
		userID:     strings.TrimSpace(userID),
		httpClient: httpClient,
	}, nil
}

func NormalizeBaseURL(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", fmt.Errorf("API URL is required")
	}
	if !strings.Contains(value, "://") {
		value = "http://" + value
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("parse API URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("API URL must use http or https")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("API URL host is required")
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func (c *Client) Health(ctx context.Context) (Health, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return Health{}, err
	}
	req.Header.Set(UserIDHeader, c.userID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Health{}, fmt.Errorf("connect to backend: %w", err)
	}
	defer resp.Body.Close()

	var payload struct {
		Status             string `json:"status"`
		DatabaseConfigured bool   `json:"database_configured"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return Health{}, fmt.Errorf("decode health response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Health{}, fmt.Errorf("health check failed with HTTP %d", resp.StatusCode)
	}

	return Health{
		HTTPStatus:         resp.StatusCode,
		Status:             payload.Status,
		DatabaseConfigured: payload.DatabaseConfigured,
	}, nil
}
