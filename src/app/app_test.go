package app

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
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

func TestRun_WatchFlagPollsUntilContextCancellation(t *testing.T) {
	loader := func(string) (config.Config, error) {
		return config.Config{App: &config.AppConfig{Watch: false}}, nil
	}

	provider := &sequencedProvider{
		id: "sample",
		snapshots: []core.NormalizedSnapshot{
			{ProviderID: "sample", CollectedAt: time.Unix(100, 0).UTC(), Rows: []core.QuotaRow{{Name: "requests", Used: 1, Limit: 100}}},
			{ProviderID: "sample", CollectedAt: time.Unix(101, 0).UTC(), Rows: []core.QuotaRow{{Name: "requests", Used: 2, Limit: 100}}},
		},
	}
	store := &recordingStore{}
	app := New(
		WithConfigLoader(loader),
		WithRegistry(stubRegistry{providers: []Provider{provider}}),
		WithStore(store),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out bytes.Buffer
	var errOut bytes.Buffer
	go func() {
		provider.waitForCalls(t, 2)
		cancel()
	}()

	err := app.Run(ctx, []string{"quotta", "-w"}, &out, &errOut)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v", err)
	}

	stdout := out.String()
	if strings.Contains(stdout, "placeholder") {
		t.Fatalf("stdout = %q, want real polling output", stdout)
	}
	for _, want := range []string{"sample", "1/100", "2/100"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout = %q, want substring %q", stdout, want)
		}
	}
	if got := len(store.savedPolls); got < 2 {
		t.Fatalf("saved poll count = %d, want at least 2", got)
	}
	if got := errOut.String(); got != "" {
		t.Fatalf("stderr = %q, want empty", got)
	}
}

func TestRun_ConfigWatchFlagCanSelectWatchMode(t *testing.T) {
	loader := func(string) (config.Config, error) {
		return config.Config{App: &config.AppConfig{Watch: true}}, nil
	}

	provider := &sequencedProvider{
		id: "sample",
		snapshots: []core.NormalizedSnapshot{
			{ProviderID: "sample", CollectedAt: time.Unix(100, 0).UTC(), Rows: []core.QuotaRow{{Name: "requests", Used: 5, Limit: 100}}},
		},
	}
	app := New(
		WithConfigLoader(loader),
		WithRegistry(stubRegistry{providers: []Provider{provider}}),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out bytes.Buffer
	var errOut bytes.Buffer
	go func() {
		provider.waitForCalls(t, 1)
		cancel()
	}()

	err := app.Run(ctx, []string{"quotta"}, &out, &errOut)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v", err)
	}

	stdout := out.String()
	if strings.Contains(stdout, "placeholder") {
		t.Fatalf("stdout = %q, want real watch output", stdout)
	}
	if !strings.Contains(stdout, "5/100") {
		t.Fatalf("stdout = %q, want rendered watch snapshot", stdout)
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

type recordingStore struct {
	mu         sync.Mutex
	savedPolls [][]core.NormalizedSnapshot
	err        error
}

func (s *recordingStore) SavePoll(_ context.Context, snapshots []core.NormalizedSnapshot) error {
	if s.err != nil {
		return s.err
	}
	copyOfSnapshots := append([]core.NormalizedSnapshot(nil), snapshots...)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.savedPolls = append(s.savedPolls, copyOfSnapshots)
	return nil
}

type sequencedProvider struct {
	id        string
	snapshots []core.NormalizedSnapshot
	err       error

	mu      sync.Mutex
	callCnt int
	cond    *sync.Cond
}

func (s *sequencedProvider) ID() string {
	return s.id
}

func (s *sequencedProvider) Fetch(context.Context) (core.NormalizedSnapshot, error) {
	if s.err != nil {
		return core.NormalizedSnapshot{}, s.err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cond == nil {
		s.cond = sync.NewCond(&s.mu)
	}
	index := s.callCnt
	if index >= len(s.snapshots) {
		index = len(s.snapshots) - 1
	}
	s.callCnt++
	s.cond.Broadcast()
	return s.snapshots[index], nil
}

func (s *sequencedProvider) waitForCalls(t *testing.T, want int) {
	t.Helper()

	deadline := time.Now().Add(time.Second)
	for {
		s.mu.Lock()
		if s.callCnt >= want {
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()

		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d provider calls", want)
		}
		time.Sleep(10 * time.Millisecond)
	}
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
