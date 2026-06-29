package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"wordmemoo/cli/internal/client"
)

const (
	defaultAPIURL = "http://localhost:8080"
	defaultUserID = "00000000-0000-0000-0000-000000000001"
)

type healthClient interface {
	Health(context.Context) (client.Health, error)
}

var newHealthClient = func(apiURL, userID string) (healthClient, error) {
	return client.New(apiURL, userID, nil)
}

func Run(ctx context.Context, input io.Reader, output, errors io.Writer) int {
	if err := run(ctx, input, output); err != nil {
		fmt.Fprintf(errors, "error: %v\n", err)
		return 1
	}
	return 0
}

func run(ctx context.Context, input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)

	fmt.Fprintln(output, "WordMemoo CLI")
	fmt.Fprintln(output)

	apiURL, err := prompt(scanner, output, "API URL", defaultAPIURL)
	if err != nil {
		return err
	}
	userID, err := prompt(scanner, output, "User ID", defaultUserID)
	if err != nil {
		return err
	}

	api, err := newHealthClient(apiURL, userID)
	if err != nil {
		return err
	}

	for {
		fmt.Fprintln(output)
		fmt.Fprintln(output, "Choose an action:")
		fmt.Fprintln(output, "  1) Health check")
		fmt.Fprintln(output, "  q) Quit")
		fmt.Fprint(output, "> ")

		if !scanner.Scan() {
			return scanner.Err()
		}

		switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
		case "1", "health":
			checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			health, err := api.Health(checkCtx)
			cancel()
			if err != nil {
				fmt.Fprintf(output, "Health check failed: %v\n", err)
				continue
			}
			fmt.Fprintf(output, "HTTP: %d\n", health.HTTPStatus)
			fmt.Fprintf(output, "Status: %s\n", health.Status)
			fmt.Fprintf(output, "Database configured: %t\n", health.DatabaseConfigured)
		case "q", "quit", "exit":
			fmt.Fprintln(output, "Goodbye.")
			return nil
		default:
			fmt.Fprintln(output, "Unknown action.")
		}
	}
}

func prompt(scanner *bufio.Scanner, output io.Writer, label, fallback string) (string, error) {
	fmt.Fprintf(output, "%s [%s]: ", label, fallback)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.ErrUnexpectedEOF
	}

	value := strings.TrimSpace(scanner.Text())
	if value == "" {
		return fallback, nil
	}
	return value, nil
}
