package main

import (
	"context"
	"os"

	"wordmemoo/cli/internal/app"
)

func main() {
	os.Exit(app.Run(context.Background(), os.Stdin, os.Stdout, os.Stderr))
}
