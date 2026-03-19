package sample

import (
	"context"
	"testing"
	"time"
)

func TestFetch_ReturnsDeterministicSnapshot(t *testing.T) {
	adapter := New()

	snapshot, err := adapter.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if got, want := snapshot.ProviderID, "sample"; got != want {
		t.Fatalf("snapshot.ProviderID = %q, want %q", got, want)
	}
	if got, want := snapshot.CollectedAt, time.Unix(0, 0).UTC(); !got.Equal(want) {
		t.Fatalf("snapshot.CollectedAt = %v, want %v", got, want)
	}
	if got, want := len(snapshot.Rows), 2; got != want {
		t.Fatalf("len(snapshot.Rows) = %d, want %d", got, want)
	}
	if got, want := snapshot.Rows[0].Name, "requests"; got != want {
		t.Fatalf("snapshot.Rows[0].Name = %q, want %q", got, want)
	}
	if got, want := snapshot.Rows[1].Name, "tokens"; got != want {
		t.Fatalf("snapshot.Rows[1].Name = %q, want %q", got, want)
	}
}
