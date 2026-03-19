package app

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"quotta/src/config"
	"quotta/src/core"
)

func TestRun_DefaultInvocationRefreshesProvidersPersistsSnapshotsAndPrintsRows(t *testing.T) {
	loader := func(string) (config.Config, error) {
		return config.Config{App: &config.AppConfig{Watch: false}}, nil
	}

	providerA := stubProvider{
		id: "sample",
		snapshot: core.NormalizedSnapshot{
			ProviderID:  "sample",
			CollectedAt: time.Unix(100, 0).UTC(),
			Rows:        []core.QuotaRow{{Name: "requests", Used: 10, Limit: 100, Reset: time.Unix(160, 0).UTC()}},
		},
	}
	providerB := stubProvider{
		id: "new-api",
		snapshot: core.NormalizedSnapshot{
			ProviderID:  "new-api",
			CollectedAt: time.Unix(101, 0).UTC(),
			Rows:        []core.QuotaRow{{Name: "tokens", Used: 25, Limit: 250, Reset: time.Unix(220, 0).UTC()}},
		},
	}
	registry := stubRegistry{providers: []Provider{providerA, providerB}}
	store := &stubStore{}

	app := New(WithConfigLoader(loader), WithRegistry(registry), WithStore(store))

	var out bytes.Buffer
	var errOut bytes.Buffer
	if err := app.Run(context.Background(), []string{"quotta"}, &out, &errOut); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := store.saved; len(got) != 2 {
		t.Fatalf("saved snapshots = %d, want 2", len(got))
	}
	assertSnapshotEqual(t, store.saved[0], providerB.snapshot)
	assertSnapshotEqual(t, store.saved[1], providerA.snapshot)

	stdout := out.String()
	for _, want := range []string{"sample", "requests", "10/100", "new-api", "tokens", "25/250"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout = %q, want substring %q", stdout, want)
		}
	}
	if stderr := errOut.String(); stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestRun_DefaultInvocationContinuesWhenProviderFails(t *testing.T) {
	loader := func(string) (config.Config, error) {
		return config.Config{App: &config.AppConfig{Watch: false}}, nil
	}

	failing := stubProvider{id: "broken", err: errors.New("adapter down")}
	working := stubProvider{
		id: "sample",
		snapshot: core.NormalizedSnapshot{
			ProviderID:  "sample",
			CollectedAt: time.Unix(100, 0).UTC(),
			Rows:        []core.QuotaRow{{Name: "requests", Used: 10, Limit: 100, Reset: time.Unix(160, 0).UTC()}},
		},
	}
	store := &stubStore{}
	app := New(
		WithConfigLoader(loader),
		WithRegistry(stubRegistry{providers: []Provider{failing, working}}),
		WithStore(store),
	)

	var out bytes.Buffer
	var errOut bytes.Buffer
	if err := app.Run(context.Background(), []string{"quotta"}, &out, &errOut); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := len(store.saved); got != 1 {
		t.Fatalf("saved snapshots = %d, want 1", got)
	}
	if !strings.Contains(out.String(), "sample") {
		t.Fatalf("stdout = %q, want working provider output", out.String())
	}
	stderr := errOut.String()
	if !strings.Contains(stderr, "broken") || !strings.Contains(stderr, "adapter down") {
		t.Fatalf("stderr = %q, want aggregated provider failure", stderr)
	}
}

func TestRun_DefaultInvocationFailsWhenAllProvidersFail(t *testing.T) {
	loader := func(string) (config.Config, error) {
		return config.Config{App: &config.AppConfig{Watch: false}}, nil
	}

	app := New(
		WithConfigLoader(loader),
		WithRegistry(stubRegistry{providers: []Provider{stubProvider{id: "broken", err: errors.New("adapter down")}}}),
		WithStore(&stubStore{}),
	)

	var out bytes.Buffer
	var errOut bytes.Buffer
	err := app.Run(context.Background(), []string{"quotta"}, &out, &errOut)
	if err == nil {
		t.Fatal("Run() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "no provider snapshots collected") {
		t.Fatalf("Run() error = %v, want no snapshots collected failure", err)
	}
	if !strings.Contains(errOut.String(), "broken") {
		t.Fatalf("stderr = %q, want provider failure details", errOut.String())
	}
}

func TestRun_WatchFlagEntersWatchModePlaceholder(t *testing.T) {
	loader := func(string) (config.Config, error) {
		return config.Config{App: &config.AppConfig{Watch: false}}, nil
	}

	app := New(WithConfigLoader(loader))

	var out bytes.Buffer
	var errOut bytes.Buffer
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
	loader := func(string) (config.Config, error) {
		return config.Config{App: &config.AppConfig{Watch: true}}, nil
	}

	app := New(WithConfigLoader(loader))

	var out bytes.Buffer
	var errOut bytes.Buffer
	if err := app.Run(context.Background(), []string{"quotta"}, &out, &errOut); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if got := out.String(); !strings.Contains(got, "Watch mode") {
		t.Fatalf("stdout = %q, want watch mode placeholder output", got)
	}
}

type stubProvider struct {
	id       string
	snapshot core.NormalizedSnapshot
	err      error
}

func (s stubProvider) ID() string {
	return s.id
}

func (s stubProvider) Fetch(context.Context) (core.NormalizedSnapshot, error) {
	if s.err != nil {
		return core.NormalizedSnapshot{}, s.err
	}
	return s.snapshot, nil
}

type stubRegistry struct {
	providers []Provider
	err       error
}

func (s stubRegistry) Providers(config.Config) ([]Provider, error) {
	if s.err != nil {
		return nil, s.err
	}
	return append([]Provider(nil), s.providers...), nil
}

type stubStore struct {
	saved []core.NormalizedSnapshot
	err   error
}

func (s *stubStore) SavePoll(_ context.Context, snapshots []core.NormalizedSnapshot) error {
	if s.err != nil {
		return s.err
	}
	s.saved = append([]core.NormalizedSnapshot(nil), snapshots...)
	return nil
}

func assertSnapshotEqual(t *testing.T, got, want core.NormalizedSnapshot) {
	t.Helper()

	if got.ProviderID != want.ProviderID {
		t.Fatalf("ProviderID = %q, want %q", got.ProviderID, want.ProviderID)
	}
	if !got.CollectedAt.Equal(want.CollectedAt) {
		t.Fatalf("CollectedAt = %v, want %v", got.CollectedAt, want.CollectedAt)
	}
	if len(got.Rows) != len(want.Rows) {
		t.Fatalf("len(Rows) = %d, want %d", len(got.Rows), len(want.Rows))
	}
	for i := range want.Rows {
		if got.Rows[i] != want.Rows[i] {
			t.Fatalf("Rows[%d] = %#v, want %#v", i, got.Rows[i], want.Rows[i])
		}
	}
}
