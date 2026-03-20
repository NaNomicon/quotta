package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"quotta/src/adapters/newapi"
	"quotta/src/adapters/sample"
	"quotta/src/config"
	"quotta/src/core"
)

type Provider interface {
	ID() string
	Fetch(ctx context.Context) (core.NormalizedSnapshot, error)
}

type Registry interface {
	Providers(cfg config.Config) ([]Provider, error)
}

type PollStore interface {
	SavePoll(ctx context.Context, snapshots []core.NormalizedSnapshot) error
}

type ConfigLoader func(path string) (config.Config, error)

type Option func(*App)

const defaultWatchInterval = 200 * time.Millisecond

type ticker interface {
	C() <-chan time.Time
	Stop()
}

type tickerFactory func(time.Duration) ticker

type App struct {
	loadConfig ConfigLoader
	registry   Registry
	store      PollStore
	newTicker  tickerFactory
}

func New(options ...Option) *App {
	app := &App{
		loadConfig: loadConfig,
		registry:   builtInRegistry{},
		newTicker: func(d time.Duration) ticker {
			return realTicker{ticker: time.NewTicker(d)}
		},
	}
	for _, option := range options {
		option(app)
	}
	return app
}

func WithConfigLoader(loader ConfigLoader) Option {
	return func(app *App) {
		app.loadConfig = loader
	}
}

func WithRegistry(registry Registry) Option {
	return func(app *App) {
		app.registry = registry
	}
}

func WithStore(store PollStore) Option {
	return func(app *App) {
		app.store = store
	}
}

func (a *App) Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)

	watch := fs.Bool("w", false, "enter watch mode")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	cfg, err := a.loadConfig("quotta.toml")
	if err != nil {
		return err
	}

	mode := core.ModeFromWatchFlag(*watch || cfg.App.Watch)
	if mode == core.ModeWatch {
		if err := a.runRefreshCycle(ctx, cfg, stdout, stderr); err != nil {
			return err
		}
		return a.runWatch(ctx, cfg, stdout, stderr)
	}

	return a.runRefreshCycle(ctx, cfg, stdout, stderr)
}

func (a *App) runWatch(ctx context.Context, cfg config.Config, stdout, stderr io.Writer) error {
	ticker := a.newTicker(defaultWatchInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C():
			if err := a.runRefreshCycle(ctx, cfg, stdout, stderr); err != nil {
				return err
			}
		}
	}
}

func (a *App) runRefreshCycle(ctx context.Context, cfg config.Config, stdout, stderr io.Writer) error {
	result, err := a.refresh(ctx, cfg)
	if len(result.failures) > 0 {
		if _, writeErr := fmt.Fprintln(stderr, strings.Join(result.failures, "\n")); writeErr != nil && err == nil {
			err = writeErr
		}
	}
	if err != nil {
		return err
	}

	return renderOneShot(stdout, result.snapshots)
}

type refreshResult struct {
	snapshots []core.NormalizedSnapshot
	failures  []string
}

func (a *App) refresh(ctx context.Context, cfg config.Config) (refreshResult, error) {
	providers, err := a.registry.Providers(cfg)
	if err != nil {
		return refreshResult{}, err
	}
	if len(providers) == 0 {
		return refreshResult{}, errors.New("no providers configured")
	}

	type providerResult struct {
		snapshot core.NormalizedSnapshot
		failure  string
	}

	results := make(chan providerResult, len(providers))
	var wg sync.WaitGroup
	for _, provider := range providers {
		wg.Add(1)
		go func(provider Provider) {
			defer wg.Done()
			snapshot, err := provider.Fetch(ctx)
			if err != nil {
				results <- providerResult{failure: fmt.Sprintf("provider %s: %v", provider.ID(), err)}
				return
			}
			results <- providerResult{snapshot: snapshot}
		}(provider)
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	result := refreshResult{}
	for item := range results {
		if item.failure != "" {
			result.failures = append(result.failures, item.failure)
			continue
		}
		result.snapshots = append(result.snapshots, item.snapshot)
	}

	sort.Slice(result.snapshots, func(i, j int) bool {
		return result.snapshots[i].ProviderID < result.snapshots[j].ProviderID
	})
	sort.Strings(result.failures)

	if len(result.snapshots) == 0 {
		return result, errors.New("no provider snapshots collected")
	}
	if a.store != nil {
		if err := a.store.SavePoll(ctx, result.snapshots); err != nil {
			return result, err
		}
	}

	return result, nil
}

func renderOneShot(w io.Writer, snapshots []core.NormalizedSnapshot) error {
	for _, snapshot := range snapshots {
		if _, err := fmt.Fprintf(w, "%s\n", snapshot.ProviderID); err != nil {
			return err
		}
		for _, row := range snapshot.Rows {
			if _, err := fmt.Fprintf(w, "  %s %d/%d\n", row.Name, row.Used, row.Limit); err != nil {
				return err
			}
		}
	}
	return nil
}

type builtInRegistry struct{}

func (builtInRegistry) Providers(config.Config) ([]Provider, error) {
	providers := []Provider{sampleProvider{adapter: sample.New()}}
	return providers, nil
}

type sampleProvider struct {
	adapter *sample.Adapter
}

func (p sampleProvider) ID() string {
	return "sample"
}

func (p sampleProvider) Fetch(ctx context.Context) (core.NormalizedSnapshot, error) {
	return p.adapter.Fetch(ctx)
}

type newAPIProvider struct {
	adapter *newapi.Adapter
}

func (p newAPIProvider) ID() string {
	return "new-api"
}

func (p newAPIProvider) Fetch(ctx context.Context) (core.NormalizedSnapshot, error) {
	return p.adapter.Fetch(ctx)
}

func loadConfig(path string) (config.Config, error) {
	return config.Load(filepath.Clean(path))
}

type realTicker struct {
	ticker *time.Ticker
}

func (t realTicker) C() <-chan time.Time {
	return t.ticker.C
}

func (t realTicker) Stop() {
	t.ticker.Stop()
}
