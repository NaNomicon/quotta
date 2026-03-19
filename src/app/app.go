package app

import (
	"context"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"quotta/src/config"
	"quotta/src/core"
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

	cfg, err := loadConfig("quotta.toml")
	if err != nil {
		return err
	}

	mode := core.ModeFromWatchFlag(*watch || cfg.App.Watch)
	if mode == core.ModeWatch {
		_, err = fmt.Fprintln(stdout, "Watch mode: polling quotas (placeholder)")
		return err
	}

	_, err = fmt.Fprintln(stdout, "Current quotas: placeholder snapshot")
	return err
}

func loadConfig(path string) (config.Config, error) {
	return config.Load(filepath.Clean(path))
}
