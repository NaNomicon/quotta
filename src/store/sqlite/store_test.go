package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"quotta/src/core"
)

func TestStore_MigrateCreatesExpectedTables(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	if got := mustCountRows(t, store, "sqlite_master", "type = 'table' AND name IN ('poll_runs', 'provider_snapshots', 'quota_entries')"); got != 3 {
		t.Fatalf("table count = %d, want 3", got)
	}
}

func TestStore_SavePoll_WritesSnapshotsAndRowsInOneTransaction(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	expected := []core.NormalizedSnapshot{
		{
			ProviderID:  "new-api",
			CollectedAt: time.Unix(100, 0).UTC(),
			Rows: []core.QuotaRow{
				{Name: "requests", Used: 25, Limit: 100, Reset: time.Unix(200, 0).UTC()},
				{Name: "tokens", Used: 75, Limit: 500, Reset: time.Unix(250, 0).UTC()},
			},
		},
		{
			ProviderID:  "sample",
			CollectedAt: time.Unix(110, 0).UTC(),
			Rows:        []core.QuotaRow{{Name: "calls", Used: 7, Limit: 50, Reset: time.Unix(300, 0).UTC()}},
		},
	}

	if err := store.SavePoll(ctx, expected); err != nil {
		t.Fatalf("SavePoll() error = %v", err)
	}

	if got := mustCountRows(t, store, "poll_runs", "1=1"); got != 1 {
		t.Fatalf("poll_runs count = %d, want 1", got)
	}
	if got := mustCountRows(t, store, "provider_snapshots", "1=1"); got != 2 {
		t.Fatalf("provider_snapshots count = %d, want 2", got)
	}
	if got := mustCountRows(t, store, "quota_entries", "1=1"); got != 3 {
		t.Fatalf("quota_entries count = %d, want 3", got)
	}

	latest, err := store.LatestSnapshots(ctx)
	if err != nil {
		t.Fatalf("LatestSnapshots() error = %v", err)
	}

	if len(latest) != len(expected) {
		t.Fatalf("len(latest) = %d, want %d", len(latest), len(expected))
	}
	assertSnapshotEqual(t, latest[0], expected[1])
	assertSnapshotEqual(t, latest[1], expected[0])
}

func TestStore_SavePoll_RollsBackWhenAnySnapshotIsInvalid(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	err := store.SavePoll(ctx, []core.NormalizedSnapshot{
		{ProviderID: "ok", CollectedAt: time.Unix(100, 0).UTC()},
		{ProviderID: "", CollectedAt: time.Unix(101, 0).UTC()},
	})
	if err == nil {
		t.Fatal("SavePoll() error = nil, want non-nil")
	}

	if got := mustCountRows(t, store, "poll_runs", "1=1"); got != 0 {
		t.Fatalf("poll_runs count = %d, want 0 after rollback", got)
	}
	if got := mustCountRows(t, store, "provider_snapshots", "1=1"); got != 0 {
		t.Fatalf("provider_snapshots count = %d, want 0 after rollback", got)
	}
	if got := mustCountRows(t, store, "quota_entries", "1=1"); got != 0 {
		t.Fatalf("quota_entries count = %d, want 0 after rollback", got)
	}
}

func newTestStore(t *testing.T) *Store {
	t.Helper()

	path := filepath.Join(t.TempDir(), "quotta.sqlite3")
	store, err := New(path)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return store
}

func mustCountRows(t *testing.T, store *Store, table string, where string) int {
	t.Helper()

	if store == nil || store.db == nil {
		t.Fatal("store db is nil")
	}

	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s`, table, where)
	var count int
	err := store.db.QueryRowContext(context.Background(), query).Scan(&count)
	if err != nil {
		t.Fatalf("countRows(%s) error = %v", table, err)
	}
	return count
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
