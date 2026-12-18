package web

import (
	"context"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/bit-engineering/belaypoint/internal/repos"
	"github.com/bit-engineering/belaypoint/internal/store"
)

const gib = int64(1) << 30

// smp is a short form of store.Sample for the tables below.
func smp(day, bytes int64) store.Sample { return store.Sample{Day: day, Bytes: bytes} }

func TestValueAtAndSum(t *testing.T) {
	a := []store.Sample{smp(10, 100), smp(20, 200)}
	b := []store.Sample{smp(15, 5)}
	for _, c := range []struct {
		day  int64
		want int64
		ok   bool
	}{{9, 0, false}, {10, 100, true}, {19, 100, true}, {25, 200, true}} {
		if v, ok := valueAt(a, c.day); v != c.want || ok != c.ok {
			t.Errorf("valueAt(%d) = %d %v", c.day, v, ok)
		}
	}
	got := sumSeries([][]store.Sample{a, b})
	want := []store.Sample{smp(10, 100), smp(15, 105), smp(20, 205)}
	if len(got) != len(want) {
		t.Fatalf("sum = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("sum = %v, want %v", got, want)
		}
	}
}

func TestGrowth(t *testing.T) {
	today := store.Day(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	for _, c := range []struct {
		name string
		s    []store.Sample
		days int64
		want change
	}{
		{"no history", nil, 30, change{}},
		{"one sample", []store.Sample{smp(today, gib)}, 30, change{}},
		{"full period", []store.Sample{smp(today-40, gib), smp(today-30, 2*gib), smp(today, 5*gib)}, 30, change{Text: "+3.0 GiB"}},
		{"shorter history", []store.Sample{smp(today-10, 5*gib), smp(today, 4*gib)}, 30, change{Text: "−1.0 GiB", Since: dayText(today - 10)}},
		{"unchanged", []store.Sample{smp(today-40, gib), smp(today, gib)}, 30, change{Text: "±0"}},
	} {
		if got := growth(c.s, today, c.days); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestTheilSen(t *testing.T) {
	// Backups add 1 GiB a day, a weekly prune frees 3.5 GiB: the net
	// trend is 0.5 GiB a day. One measurement is off by 100 GiB (e.g. taken
	// while a prune rewrote packs) and must not matter.
	var s []store.Sample
	for d := int64(0); d < 120; d++ {
		v := 100*gib + d*gib - (d/7)*7*gib/2
		if d == 60 {
			v += 100 * gib
		}
		s = append(s, store.Sample{Day: d, Bytes: v})
	}
	if got := theilSen(s) / float64(gib); math.Abs(got-0.5) > 0.05 {
		t.Errorf("slope = %.2f GiB/day, want about 0.5", got)
	}
}

func TestForecast(t *testing.T) {
	today := store.Day(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	vol := func(days int64, perDay int64) []store.VolumeSample {
		var out []store.VolumeSample
		for d := today - days; d <= today; d++ {
			used := 500*gib + (d-today)*perDay
			out = append(out, store.VolumeSample{Day: d, Total: 1000 * gib, Used: used, Avail: 1000*gib - used})
		}
		return out
	}
	for _, c := range []struct {
		name string
		vol  []store.VolumeSample
		want []string
	}{
		{"no history", nil, nil},
		{"too short", vol(5, gib), []string{"at least 14 days", dayText(today - 5)}},
		{"flat", vol(30, 0), []string{"not growing", "last 30 days"}},
		// 400 GiB to 90 %: 400 days; 500 GiB to full: 500 days.
		{"growing", vol(100, gib), []string{"about 30.4 GiB per month", "90 %", "around Jul 2027 (in about 13 months)", "full around Oct 2027 (in about 16 months)"}},
		{"slow", vol(100, 10<<20), []string{"in more than 10 years"}},
	} {
		got := forecast(c.vol, today)
		if c.want == nil && got != "" {
			t.Errorf("%s: %q", c.name, got)
		}
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q lacks %q", c.name, got, w)
			}
		}
	}
}

func TestPolyline(t *testing.T) {
	// Axis 100..200 and 0..1000: the value at 100 comes from day 50, the
	// last value is carried to today.
	s := []store.Sample{smp(50, 500), smp(150, 1000)}
	if got := polyline(s, 100, 200, 1000); got != "0.0,100.0 500.0,0.0 1000.0,0.0" {
		t.Errorf("points = %q", got)
	}
}

func TestAddGrowth(t *testing.T) {
	today := store.Day(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	rows := []repoRow{
		{Path: "amy/a", Owner: "amy", Bytes: 30 * gib, Size: "30.0 GiB"},
		{Path: "amy/b", Owner: "amy", Bytes: 20 * gib, Size: "20.0 GiB"},
		{Path: "bob/x", Owner: "bob", Bytes: 10 * gib, Size: "10.0 GiB"},
	}
	d := storage(rows, nil)
	hist := map[string][]store.Sample{
		"amy/a": {smp(today-400, 10*gib), smp(today-30, 20*gib), smp(today, 30*gib)},
		"amy/b": {smp(today-10, 20*gib), smp(today, 20*gib)}, // new: counts as growth
		"bob/x": {smp(today, 10*gib)},
		"gone":  {smp(today, 99*gib)}, // missing repositories are left out
	}
	addGrowth(d, hist, nil, today)
	g := d.Growth
	if len(g.Rows) != 2 || g.Rows[0].Name != "amy" || g.Rows[0].Class != "series-1" {
		t.Fatalf("rows %+v", g.Rows)
	}
	if g.Rows[0].Short.Text != "+30.0 GiB" || g.Rows[0].Long.Text != "+40.0 GiB" || g.Rows[0].Long.Since != "" {
		t.Errorf("amy %+v", g.Rows[0])
	}
	if g.Rows[1].Short.Text != "" {
		t.Errorf("bob with one sample %+v", g.Rows[1])
	}
	if g.Users == nil || len(g.Users.Lines) != 2 || g.Users.Start != dayText(today-chartDays) || g.Users.Max != "50.0 GiB" {
		t.Errorf("chart %+v", g.Users)
	}
	if g.FirstDay != dayText(today-400) || g.Volume != nil || g.Forecast != "" {
		t.Errorf("first %q, volume %+v, forecast %q", g.FirstDay, g.Volume, g.Forecast)
	}
	if d.Repos[0].Path != "amy/a" || d.Repos[0].Short.Text != "+10.0 GiB" {
		t.Errorf("repo growth %+v", d.Repos[0])
	}
}

func TestStoragePageHistory(t *testing.T) {
	e := newEnv(t, nil, true)
	ctx := context.Background()
	makeRepo(t, e.reposDir, "alice/main")
	_ = e.store.SyncRepos(ctx, []string{"alice/main"})
	now := time.Now()
	for i := 20; i >= 0; i-- {
		at := now.Add(-time.Duration(i) * 24 * time.Hour)
		_ = e.store.SetRepoUsage(ctx, "alice/main", repos.Usage{Bytes: int64(100-i) * gib}, at)
		used := int64(400-i) * gib
		_ = e.store.SetVolumeUsage(ctx, repos.FSUsage{Total: 1000 * gib, Free: 1000*gib - used, Avail: 1000*gib - used}, at)
	}
	w := getWithCookie(e.h, "/storage", login(t, e))
	body := w.Body.String()
	if w.Code != http.StatusOK {
		t.Fatalf("storage: %d", w.Code)
	}
	for _, want := range []string{"Volume trend", "Growing about 30.4 GiB per month", `<svg class="line"`, "<polyline",
		"Growth per user", "&#43;20.0 GiB <small class=\"muted\">since"} {
		if !strings.Contains(body, want) {
			t.Errorf("storage page lacks %q", want)
		}
	}
	if strings.Contains(body, "style=") {
		t.Error("storage page uses a style attribute (blocked by the CSP)")
	}
}
