package app

import (
	"context"
	"flag"
	"fmt"
	"io"
)

type App struct{}

func New() *App {
	return &App{}
}

func (a *App) Run(_ context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)

	watch := fs.Bool("w", false, "enter watch mode")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	if *watch {
		_, err := fmt.Fprintln(stdout, "Watch mode: polling quotas (placeholder)")
		return err
	}

	_, err := fmt.Fprintln(stdout, "Current quotas: placeholder snapshot")
	return err
}
