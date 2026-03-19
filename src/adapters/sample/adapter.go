package sample

import (
	"context"
	"time"

	"quotta/src/core"
)

type Adapter struct{}

func New() *Adapter {
	return &Adapter{}
}

func (a *Adapter) Fetch(context.Context) (core.NormalizedSnapshot, error) {
	return core.NormalizedSnapshot{
		ProviderID:  "sample",
		CollectedAt: time.Unix(0, 0).UTC(),
		Rows: []core.QuotaRow{
			{Name: "requests", Used: 10, Limit: 100, Reset: time.Unix(3600, 0).UTC()},
			{Name: "tokens", Used: 25, Limit: 250, Reset: time.Unix(7200, 0).UTC()},
		},
	}, nil
}
