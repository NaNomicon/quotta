package main

import (
	"context"
	"os"

	"quotta/src/app"
)

func main() {
	if err := app.New().Run(context.Background(), os.Args, os.Stdout, os.Stderr); err != nil {
		os.Exit(1)
	}
}
