package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/bit-engineering/belaypoint/internal/repos"
)

func TestRepoHistory(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)
	if err := s.SyncRepos(ctx, []string{"a/one"}); err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	for i, at := range []time.Time{day, day.Add(5 * time.Hour), day.Add(24 * time.Hour)} {
		if err := s.SetRepoUsage(ctx, "a/one", repos.Usage{Bytes: int64(100 * (i + 1))}, at); err != nil {
			t.Fatal(err)
		}
	}
	// Unknown repositories get no history.
	if err := s.SetRepoUsage(ctx, "x/unknown", repos.Usage{Bytes: 1}, day); err != nil {
		t.Fatal(err)
	}
	h, err := s.RepoHistory(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []Sample{{Day(day), 200}, {Day(day) + 1, 300}} // last of the day wins
	if len(h) != 1 || len(h["a/one"]) != 2 || h["a/one"][0] != want[0] || h["a/one"][1] != want[1] {
		t.Errorf("history = %v, want a/one: %v", h, want)
	}
	if h, _ := s.RepoHistory(ctx, Day(day)+1); len(h["a/one"]) != 1 {
		t.Errorf("from filter: %v", h)
	}

	// Removing the missing repository removes its history.
	if err := s.SyncRepos(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteMissingRepo(ctx, "a/one"); err != nil {
		t.Fatal(err)
	}
	if h, _ := s.RepoHistory(ctx, 0); len(h) != 0 {
		t.Errorf("history after delete: %v", h)
	}
}

func TestVolumeHistory(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)
	at := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	_ = s.SetVolumeUsage(ctx, repos.FSUsage{Total: 1000, Free: 400, Avail: 350}, at)
	_ = s.SetVolumeUsage(ctx, repos.FSUsage{Total: 1000, Free: 300, Avail: 250}, at.Add(time.Hour))
	got, err := s.VolumeHistory(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != (VolumeSample{Day: Day(at), Total: 1000, Used: 700, Avail: 250}) {
		t.Errorf("volume history = %+v", got)
	}
}

func TestThinHistory(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)
	if err := s.SyncRepos(ctx, []string{"a/one"}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	today := Day(now)
	// A daily sample for 4 years.
	for d := today - 4*365; d <= today; d++ {
		at := DayTime(d).Add(time.Hour)
		if err := s.SetRepoUsage(ctx, "a/one", repos.Usage{Bytes: d}, at); err != nil {
			t.Fatal(err)
		}
		if err := s.SetVolumeUsage(ctx, repos.FSUsage{Total: 10, Free: 5}, at); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 { // idempotent
		if err := s.ThinHistory(ctx, now); err != nil {
			t.Fatal(err)
		}
	}
	h, _ := s.RepoHistory(ctx, 0)
	vol, _ := s.VolumeHistory(ctx, 0)
	samples := h["a/one"]
	daily, weekly := today-Day(now.Add(-HistoryDailyFor)), int64(0)
	var monthly int64
	for i, smp := range samples {
		age := today - smp.Day
		switch {
		case age < 90:
			// all kept
		case age < 730:
			weekly++
		default:
			monthly++
		}
		if i > 0 && age >= 90 && samples[i-1].Day/7 == smp.Day/7 && today-samples[i-1].Day >= 90 {
			t.Errorf("two samples in one week at age %d", age)
		}
	}
	// 90 daily, about 640/7 weekly, about 730/30 monthly.
	if int64(len(samples))-weekly-monthly != daily || weekly < 88 || weekly > 94 || monthly < 23 || monthly > 27 {
		t.Errorf("%d samples: %d daily (want %d), %d weekly, %d monthly", len(samples), int64(len(samples))-weekly-monthly, daily, weekly, monthly)
	}
	if len(vol) != len(samples) {
		t.Errorf("volume samples %d, repo samples %d", len(vol), len(samples))
	}
	if samples[len(samples)-1].Day != today {
		t.Error("newest sample removed")
	}
}

// History days are calendar days in the store's time zone (TZ), not UTC
// days: 00:30 in Berlin is still the previous day in UTC.
func TestHistoryLocalDay(t *testing.T) {
	ctx := context.Background()
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, filepath.Join(t.TempDir(), "belaypoint.db"), berlin)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	_ = s.SyncRepos(ctx, []string{"a/one"})
	late := time.Date(2026, 3, 1, 23, 30, 0, 0, berlin) // 22:30 UTC, same day
	early := late.Add(time.Hour)                        // 00:30 on 2 March, 23:30 UTC on 1 March
	_ = s.SetRepoUsage(ctx, "a/one", repos.Usage{Bytes: 1}, late.UTC())
	_ = s.SetRepoUsage(ctx, "a/one", repos.Usage{Bytes: 2}, early.UTC())
	_ = s.SetVolumeUsage(ctx, repos.FSUsage{Total: 10}, early.UTC())
	h, _ := s.RepoHistory(ctx, 0)
	if got := h["a/one"]; len(got) != 2 || DayTime(got[0].Day).Format("2006-01-02") != "2026-03-01" ||
		DayTime(got[1].Day).Format("2006-01-02") != "2026-03-02" {
		t.Errorf("days %v", got)
	}
	if vol, _ := s.VolumeHistory(ctx, 0); len(vol) != 1 || DayTime(vol[0].Day).Format("2006-01-02") != "2026-03-02" {
		t.Errorf("volume days %v", vol)
	}
}
