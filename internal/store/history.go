package store

import (
	"context"
	"fmt"
	"time"

	"github.com/bit-engineering/belaypoint/internal/repos"
)

// Thinning of the size history (#9): samples are daily for
// HistoryDailyFor, then one per week, and one per month after
// HistoryWeeklyFor. The table stays small (about 50 + 90 + 12 per year
// rows per repository) while the long-term trend is kept.
const (
	HistoryDailyFor  = 90 * 24 * time.Hour
	HistoryWeeklyFor = 2 * 365 * 24 * time.Hour
)

// Day returns the history day of t: its calendar date in t's time zone,
// counted in days since 1970-01-01. The store converts to its time zone
// (TZ) first, so a day is the admin's local day, not a UTC day.
func Day(t time.Time) int64 {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// DayTime returns a history day as a date (midnight, in UTC only so that
// the calendar date is kept; format it, do not convert it).
func DayTime(day int64) time.Time { return time.Unix(day*86400, 0).UTC() }

// day is the history day of t in the store's time zone.
func (s *Store) day(t time.Time) int64 { return Day(t.In(s.loc)) }

// Sample is one point of a size history.
type Sample struct {
	Day   int64
	Bytes int64
}

// VolumeSample is one point of the volume history.
type VolumeSample struct {
	Day                int64
	Total, Used, Avail int64
}

// SetVolumeUsage records the volume's size and free space for the day of
// at (the last call of a day wins).
func (s *Store) SetVolumeUsage(ctx context.Context, u repos.FSUsage, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO volume_history (day, total, used, avail) VALUES (?, ?, ?, ?)
		 ON CONFLICT (day) DO UPDATE SET total = excluded.total, used = excluded.used, avail = excluded.avail`,
		s.day(at), u.Total, u.Used(), u.Avail)
	if err != nil {
		return fmt.Errorf("storing volume usage: %w", err)
	}
	return nil
}

// RepoHistory returns the size samples of all repositories since day
// from, by repository path, oldest first.
func (s *Store) RepoHistory(ctx context.Context, from int64) (map[string][]Sample, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT repo, day, bytes FROM repo_history WHERE day >= ? ORDER BY repo, day`, from)
	if err != nil {
		return nil, fmt.Errorf("reading size history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]Sample{}
	for rows.Next() {
		var repo string
		var smp Sample
		if err := rows.Scan(&repo, &smp.Day, &smp.Bytes); err != nil {
			return nil, fmt.Errorf("reading size history: %w", err)
		}
		out[repo] = append(out[repo], smp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading size history: %w", err)
	}
	return out, nil
}

// VolumeHistory returns the volume samples since day from, oldest first.
func (s *Store) VolumeHistory(ctx context.Context, from int64) ([]VolumeSample, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT day, total, used, avail FROM volume_history WHERE day >= ? ORDER BY day`, from)
	if err != nil {
		return nil, fmt.Errorf("reading volume history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []VolumeSample
	for rows.Next() {
		var v VolumeSample
		if err := rows.Scan(&v.Day, &v.Total, &v.Used, &v.Avail); err != nil {
			return nil, fmt.Errorf("reading volume history: %w", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading volume history: %w", err)
	}
	return out, nil
}

// ThinHistory reduces old samples: older than HistoryDailyFor to the last
// sample of each 7-day bucket, older than HistoryWeeklyFor to the last of
// each 30-day bucket. Buckets are fixed (day / 7, day / 30), so running it
// again changes nothing.
func (s *Store) ThinHistory(ctx context.Context, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("thinning history: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, step := range []struct {
		age    time.Duration
		bucket int
	}{{HistoryDailyFor, 7}, {HistoryWeeklyFor, 30}} {
		before := s.day(now.Add(-step.age))
		// The bucket size is one of the two constants above, not input.
		for _, q := range []string{
			fmt.Sprintf(`DELETE FROM repo_history AS h WHERE h.day < ?1 AND EXISTS (
				SELECT 1 FROM repo_history AS n
				WHERE n.repo = h.repo AND n.day / %[1]d = h.day / %[1]d AND n.day > h.day)`, step.bucket),
			fmt.Sprintf(`DELETE FROM volume_history AS h WHERE h.day < ?1 AND EXISTS (
				SELECT 1 FROM volume_history AS n
				WHERE n.day / %[1]d = h.day / %[1]d AND n.day > h.day)`, step.bucket),
		} {
			if _, err := tx.ExecContext(ctx, q, before); err != nil {
				return fmt.Errorf("thinning history: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("thinning history: %w", err)
	}
	return nil
}
