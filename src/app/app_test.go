package app

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRun_DefaultInvocationPrintsCurrentQuotasOnce(t *testing.T) {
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
