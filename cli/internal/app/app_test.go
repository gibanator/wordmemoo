package app

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"wordmemoo/cli/internal/client"
)

func TestRunHealthThenQuit(t *testing.T) {
	originalNewHealthClient := newHealthClient
	t.Cleanup(func() {
		newHealthClient = originalNewHealthClient
	})

	var gotAPIURL string
	var gotUserID string
	newHealthClient = func(apiURL, userID string) (healthClient, error) {
		gotAPIURL = apiURL
		gotUserID = userID
		return fakeHealthClient{
			health: client.Health{
				HTTPStatus:         200,
				Status:             "ok",
				DatabaseConfigured: false,
			},
		}, nil
	}

	input := strings.NewReader("http://example.test\nuser-1\n1\nq\n")
	var output bytes.Buffer
	var errors bytes.Buffer

	code := Run(context.Background(), input, &output, &errors)
	if code != 0 {
		t.Fatalf("Run() code = %d, errors = %s", code, errors.String())
	}
	if gotAPIURL != "http://example.test" {
		t.Fatalf("API URL = %q, want http://example.test", gotAPIURL)
	}
	if gotUserID != "user-1" {
		t.Fatalf("user ID = %q, want user-1", gotUserID)
	}
	if !strings.Contains(output.String(), "Status: ok") {
		t.Fatalf("output missing health status: %s", output.String())
	}
	if !strings.Contains(output.String(), "Database configured: false") {
		t.Fatalf("output missing database state: %s", output.String())
	}
}

type fakeHealthClient struct {
	health client.Health
}

func (f fakeHealthClient) Health(context.Context) (client.Health, error) {
	return f.health, nil
}
