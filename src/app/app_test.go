package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_DefaultInvocationPrintsCurrentQuotasOnce(t *testing.T) {
	workdir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workdir, "quotta.toml"), []byte("[app]\nwatch = false\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	if err := os.Chdir(workdir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	var out bytes.Buffer
	var errOut bytes.Buffer
	app := New()

	if err := app.Run(context.Background(), []string{"quotta"}, &out, &errOut); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := out.String(); !strings.Contains(got, "Current quotas") {
		t.Fatalf("stdout = %q, want placeholder current quotas output", got)
	}
	if got := out.String(); strings.Contains(strings.ToLower(got), "watch") {
		t.Fatalf("stdout = %q, want one-shot output without watch mode", got)
	}
	if got := errOut.String(); got != "" {
		t.Fatalf("stderr = %q, want empty", got)
	}
}

func TestRun_WatchFlagEntersWatchMode(t *testing.T) {
	workdir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workdir, "quotta.toml"), []byte("[app]\nwatch = false\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	if err := os.Chdir(workdir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	var out bytes.Buffer
	var errOut bytes.Buffer
	app := New()

	if err := app.Run(context.Background(), []string{"quotta", "-w"}, &out, &errOut); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := out.String(); !strings.Contains(got, "Watch mode") {
		t.Fatalf("stdout = %q, want watch mode placeholder output", got)
	}
	if got := errOut.String(); got != "" {
		t.Fatalf("stderr = %q, want empty", got)
	}
}

func TestRun_ConfigWatchFlagCanSelectWatchMode(t *testing.T) {
	workdir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workdir, "quotta.toml"), []byte("[app]\nwatch = true\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	if err := os.Chdir(workdir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldwd) })

	var out bytes.Buffer
	var errOut bytes.Buffer
	app := New()

	if err := app.Run(context.Background(), []string{"quotta"}, &out, &errOut); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := out.String(); !strings.Contains(got, "Watch mode") {
		t.Fatalf("stdout = %q, want watch mode placeholder output", got)
	}
}
