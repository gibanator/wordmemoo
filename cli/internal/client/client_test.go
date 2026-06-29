package client

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
)

func TestNormalizeBaseURL(t *testing.T) {
	tests := map[string]string{
		"localhost:8080":          "http://localhost:8080",
		"http://localhost:8080/":  "http://localhost:8080",
		"https://example.test/v1": "https://example.test/v1",
	}

	for input, want := range tests {
		got, err := NormalizeBaseURL(input)
		if err != nil {
			t.Fatalf("NormalizeBaseURL(%q) error: %v", input, err)
		}
		if got != want {
			t.Fatalf("NormalizeBaseURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestHealthSendsUserIDHeaderAndParsesResponse(t *testing.T) {
	var gotUserID string
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotUserID = r.Header.Get(UserIDHeader)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(bytes.NewBufferString(`{"status":"ok","database_configured":true}`)),
			}, nil
		}),
	}

	api, err := New("http://example.test", "test-user", httpClient)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	health, err := api.Health(context.Background())
	if err != nil {
		t.Fatalf("Health() error: %v", err)
	}
	if gotUserID != "test-user" {
		t.Fatalf("user header = %q, want test-user", gotUserID)
	}
	if health.HTTPStatus != http.StatusOK || health.Status != "ok" || !health.DatabaseConfigured {
		t.Fatalf("unexpected health response: %+v", health)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
