package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"quotta/src/core"
)

type Store struct {
	db *sql.DB
}

func New(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) Migrate(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("sqlite store is nil")
	}

	_, err := s.db.ExecContext(ctx, schema)
	return err
}

func (s *Store) SavePoll(ctx context.Context, snapshots []core.NormalizedSnapshot) (err error) {
	if s == nil || s.db == nil {
		return errors.New("sqlite store is nil")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	runResult, err := tx.ExecContext(ctx, `INSERT INTO poll_runs (created_at) VALUES (?)`, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return err
	}
	runID, err := runResult.LastInsertId()
	if err != nil {
		return err
	}

	for _, snapshot := range snapshots {
		if snapshot.ProviderID == "" {
			return errors.New("snapshot provider id is required")
		}
		if snapshot.CollectedAt.IsZero() {
			return errors.New("snapshot collected at is required")
		}

		providerResult, err := tx.ExecContext(ctx, `INSERT INTO provider_snapshots (poll_run_id, provider_id, collected_at) VALUES (?, ?, ?)`, runID, snapshot.ProviderID, snapshot.CollectedAt.UTC().Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		providerSnapshotID, err := providerResult.LastInsertId()
		if err != nil {
			return err
		}

		for _, row := range snapshot.Rows {
			if row.Name == "" {
				return errors.New("quota row name is required")
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO quota_entries (provider_snapshot_id, name, used, quota_limit, reset_at) VALUES (?, ?, ?, ?, ?)`, providerSnapshotID, row.Name, row.Used, row.Limit, row.Reset.UTC().Format(time.RFC3339Nano)); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (s *Store) LatestSnapshots(ctx context.Context) ([]core.NormalizedSnapshot, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("sqlite store is nil")
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT ps.id, ps.provider_id, ps.collected_at
FROM provider_snapshots ps
JOIN (
    SELECT provider_id, MAX(collected_at) AS collected_at
    FROM provider_snapshots
    GROUP BY provider_id
) latest
ON latest.provider_id = ps.provider_id AND latest.collected_at = ps.collected_at
ORDER BY ps.collected_at DESC, ps.id DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []core.NormalizedSnapshot
	for rows.Next() {
		var id int64
		var providerID string
		var collectedAtRaw string
		if err := rows.Scan(&id, &providerID, &collectedAtRaw); err != nil {
			return nil, err
		}
		collectedAt, err := time.Parse(time.RFC3339Nano, collectedAtRaw)
		if err != nil {
			return nil, err
		}

		quotaRows, err := s.rowsForSnapshot(ctx, id)
		if err != nil {
			return nil, err
		}

		snapshots = append(snapshots, core.NormalizedSnapshot{
			ProviderID:  providerID,
			CollectedAt: collectedAt,
			Rows:        quotaRows,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return snapshots, nil
}

func (s *Store) countRows(ctx context.Context, table string, where string) (int, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("sqlite store is nil")
	}

	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s`, table, where)
	var count int
	if err := s.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (s *Store) rowsForSnapshot(ctx context.Context, snapshotID int64) ([]core.QuotaRow, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT name, used, quota_limit, reset_at
FROM quota_entries
WHERE provider_snapshot_id = ?
ORDER BY id ASC
`, snapshotID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quotaRows []core.QuotaRow
	for rows.Next() {
		var row core.QuotaRow
		var resetAtRaw string
		if err := rows.Scan(&row.Name, &row.Used, &row.Limit, &resetAtRaw); err != nil {
			return nil, err
		}
		resetAt, err := time.Parse(time.RFC3339Nano, resetAtRaw)
		if err != nil {
			return nil, err
		}
		row.Reset = resetAt
		quotaRows = append(quotaRows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return quotaRows, nil
}
