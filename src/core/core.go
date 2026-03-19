package core

import (
	"context"
	"time"
)

type Mode string

const (
	ModeOneShot Mode = "one-shot"
	ModeWatch   Mode = "watch"
)

func ModeFromWatchFlag(watch bool) Mode {
	if watch {
		return ModeWatch
	}
	return ModeOneShot
}

type QuotaRow struct {
	Name  string
	Used  int64
	Limit int64
	Reset time.Time
}

type NormalizedSnapshot struct {
	ProviderID  string
	CollectedAt time.Time
	Rows        []QuotaRow
}

type Adapter interface {
	Fetch(ctx context.Context) (NormalizedSnapshot, error)
}
