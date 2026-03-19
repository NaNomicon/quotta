package core

import (
	"context"
	"testing"
	"time"
)

func TestModeFromWatchFlag_SelectsExpectedMode(t *testing.T) {
	if got := ModeFromWatchFlag(false); got != ModeOneShot {
		t.Fatalf("ModeFromWatchFlag(false) = %v, want %v", got, ModeOneShot)
	}
	if got := ModeFromWatchFlag(true); got != ModeWatch {
		t.Fatalf("ModeFromWatchFlag(true) = %v, want %v", got, ModeWatch)
	}
}

func TestNormalizedSnapshot_AllowsMultipleQuotaRows(t *testing.T) {
	snapshot := NormalizedSnapshot{
		ProviderID:  "new-api",
		CollectedAt: time.Unix(123, 0).UTC(),
		Rows: []QuotaRow{
			{Name: "requests", Used: 12, Limit: 100},
			{Name: "tokens", Used: 50, Limit: 500},
		},
	}

	if len(snapshot.Rows) != 2 {
		t.Fatalf("len(snapshot.Rows) = %d, want 2", len(snapshot.Rows))
	}
}

func TestAdapterInterface_DescribesFetchContract(t *testing.T) {
	var _ Adapter = (*stubAdapter)(nil)
	_ = context.Background()
}

type stubAdapter struct{}

func (stubAdapter) Fetch(context.Context) (NormalizedSnapshot, error) {
	return NormalizedSnapshot{}, nil
}
