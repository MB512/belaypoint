package web

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bit-engineering/belaypoint/internal/store"
)

// Size history on the Storage page (#9): growth per user and repository,
// line charts and a forecast for the volume.

// History reads the size history (implemented by *store.Store).
type History interface {
	RepoHistory(ctx context.Context, from int64) (map[string][]store.Sample, error)
	VolumeHistory(ctx context.Context, from int64) ([]store.VolumeSample, error)
}

const (
	// chartDays is the time span of the charts and the long growth column.
	chartDays = 365
	// shortDays is the short growth column.
	shortDays = 30
	// forecastDays is the window of the volume trend: long enough to span
	// several prunes, short enough to follow a change in the backups.
	forecastDays = 180
	// minForecastSpan is the history a forecast needs at least.
	minForecastSpan = 14
	// Chart coordinates: the SVG is stretched to the page width
	// (preserveAspectRatio="none"), lines keep their width
	// (vector-effect="non-scaling-stroke").
	chartW, chartH = 1000.0, 200.0
)

// change is a size difference for the growth columns.
type change struct {
	Text  string // "+12.3 GiB"; "" without history
	Since string // start date if the history is shorter than the period
}

// series is one line of a chart.
type series struct {
	Name, Class string
	Points      string // SVG polyline points
	Last        string // newest value, for the accessible name
}

// lineChart is a chart with a shared value axis from 0 to Max.
type lineChart struct {
	Lines      []series
	Max        string // top of the value axis
	Mid        string // middle grid line
	Start, End string // dates of the time axis
}

// userGrowth is one row of the growth table.
type userGrowth struct {
	Name, Class, Size string
	Short, Long       change
}

// growthData is the history part of the Storage page.
type growthData struct {
	// Volume is the used and total space over time; nil without at least
	// two days of volume history.
	Volume *lineChart
	// Forecast describes the volume trend in one or two sentences.
	Forecast string
	// Users is the backup size per user over time; nil without at least
	// two days of history.
	Users *lineChart
	Rows  []userGrowth
	// FirstDay is the date of the oldest sample ("" without history).
	FirstDay string
}

// dayText formats a history day (a local calendar date).
func dayText(d int64) string { return store.DayTime(d).Format("2006-01-02") }

// valueAt returns the newest sample at or before day (samples are sorted).
func valueAt(s []store.Sample, day int64) (int64, bool) {
	i, found := slices.BinarySearchFunc(s, day, func(e store.Sample, d int64) int { return cmp.Compare(e.Day, d) })
	if found {
		return s[i].Bytes, true
	}
	if i == 0 {
		return 0, false
	}
	return s[i-1].Bytes, true
}

// sumSeries adds the repositories' histories into one series: on every
// day that any of them has a sample, the sum of each one's newest sample
// up to that day (a repository without sample yet counts as 0).
func sumSeries(list [][]store.Sample) []store.Sample {
	var days []int64
	for _, s := range list {
		for _, smp := range s {
			days = append(days, smp.Day)
		}
	}
	slices.Sort(days)
	days = slices.Compact(days)
	out := make([]store.Sample, 0, len(days))
	for _, d := range days {
		var sum int64
		for _, s := range list {
			v, _ := valueAt(s, d)
			sum += v
		}
		out = append(out, store.Sample{Day: d, Bytes: sum})
	}
	return out
}

// growth is the change of a series over the last days up to its newest
// sample. With a shorter history the change since its first sample is
// given, with that date.
func growth(s []store.Sample, today int64, days int64) change {
	if len(s) < 2 {
		return change{}
	}
	from := today - days
	base, ok := valueAt(s, from)
	var c change
	if !ok {
		base = s[0].Bytes
		c.Since = dayText(s[0].Day)
	}
	diff := s[len(s)-1].Bytes - base
	switch {
	case diff > 0:
		c.Text = "+" + formatBytes(diff)
	case diff < 0:
		c.Text = "−" + formatBytes(-diff)
	default:
		c.Text = "±0"
	}
	return c
}

// chartRange is the time axis of the charts: the last chartDays, or less
// if the history is shorter. ok is false with less than two days.
func chartRange(first, today int64) (from int64, ok bool) {
	from = max(today-chartDays, first)
	return from, today > from
}

// polyline turns a series into SVG points on the axis from..today and
// 0..top. The value at from is carried in from an older sample, and the
// newest value is carried forward to today, so every line spans the
// period it has data for.
func polyline(s []store.Sample, from, today int64, top float64) string {
	x := func(d int64) float64 { return float64(d-from) * chartW / float64(today-from) }
	y := func(v int64) float64 { return chartH - float64(v)*chartH/top }
	var b strings.Builder
	point := func(d, v int64) {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strconv.FormatFloat(x(d), 'f', 1, 64))
		b.WriteByte(',')
		b.WriteString(strconv.FormatFloat(y(v), 'f', 1, 64))
	}
	if v, ok := valueAt(s, from); ok {
		point(from, v)
	}
	last := int64(-1)
	for _, smp := range s {
		if smp.Day > from {
			point(smp.Day, smp.Bytes)
			last = smp.Bytes
		}
	}
	if last < 0 {
		last, _ = valueAt(s, today)
	}
	if len(s) > 0 && s[len(s)-1].Day < today {
		point(today, last)
	}
	return b.String()
}

// axis fills the value labels of a chart with top as maximum.
func (c *lineChart) axis(top int64, from, today int64) {
	c.Max, c.Mid = formatBytes(top), formatBytes(top/2)
	c.Start, c.End = dayText(from), dayText(today)
}

// userLines builds the per-user chart and table. users are the user
// names in legend order with their classes; byUser their repositories'
// histories.
func userLines(users []string, class map[string]string, size map[string]string, byUser map[string][][]store.Sample, today int64) (*lineChart, []userGrowth, int64) {
	first := int64(math.MaxInt64)
	sums := map[string][]store.Sample{}
	var top int64
	for _, u := range users {
		s := sumSeries(byUser[u])
		sums[u] = s
		if len(s) > 0 {
			first = min(first, s[0].Day)
		}
	}
	var rows []userGrowth
	for _, u := range users {
		rows = append(rows, userGrowth{
			Name: u, Class: class[u], Size: size[u],
			Short: growth(sums[u], today, shortDays), Long: growth(sums[u], today, chartDays),
		})
	}
	if first == math.MaxInt64 {
		return nil, rows, 0
	}
	from, ok := chartRange(first, today)
	if !ok {
		return nil, rows, first
	}
	for _, s := range sums {
		for _, smp := range s {
			if smp.Day >= from {
				top = max(top, smp.Bytes)
			}
		}
		if v, ok := valueAt(s, from); ok {
			top = max(top, v)
		}
	}
	if top <= 0 {
		return nil, rows, first
	}
	c := &lineChart{}
	c.axis(top, from, today)
	for _, u := range users {
		if len(sums[u]) == 0 {
			continue
		}
		v, _ := valueAt(sums[u], today)
		c.Lines = append(c.Lines, series{
			Name: u, Class: class[u], Points: polyline(sums[u], from, today, float64(top)), Last: formatBytes(v),
		})
	}
	return c, rows, first
}

// volumeChart draws the used space and the size of the volume.
func volumeChart(vol []store.VolumeSample, today int64) *lineChart {
	if len(vol) == 0 {
		return nil
	}
	from, ok := chartRange(vol[0].Day, today)
	if !ok {
		return nil
	}
	var used, total []store.Sample
	var top int64
	for _, v := range vol {
		used = append(used, store.Sample{Day: v.Day, Bytes: v.Used})
		total = append(total, store.Sample{Day: v.Day, Bytes: v.Total})
		if v.Day >= from {
			top = max(top, v.Total, v.Used)
		}
	}
	if t, ok := valueAt(total, from); ok {
		top = max(top, t)
	}
	if top <= 0 {
		return nil
	}
	c := &lineChart{}
	c.axis(top, from, today)
	u, _ := valueAt(used, today)
	t, _ := valueAt(total, today)
	c.Lines = []series{
		{Name: "volume size", Class: "total", Points: polyline(total, from, today, float64(top)), Last: formatBytes(t)},
		{Name: "used", Class: "used", Points: polyline(used, from, today, float64(top)), Last: formatBytes(u)},
	}
	return c
}

// theilSen returns the slope (bytes per day) of the Theil-Sen estimator:
// the median of the slopes between all pairs of points. Over a window of
// several prunes it is the net growth (backups minus what prune frees);
// unlike a least squares fit, it barely moves for single outliers or for
// where the window starts in the saw-tooth of the prunes.
func theilSen(s []store.Sample) float64 {
	var slopes []float64
	for i := range s {
		for j := i + 1; j < len(s); j++ {
			if dd := s[j].Day - s[i].Day; dd > 0 {
				slopes = append(slopes, float64(s[j].Bytes-s[i].Bytes)/float64(dd))
			}
		}
	}
	if len(slopes) == 0 {
		return 0
	}
	slices.Sort(slopes)
	n := len(slopes)
	if n%2 == 1 {
		return slopes[n/2]
	}
	return (slopes[n/2-1] + slopes[n/2]) / 2
}

// forecast describes the trend of the used space over the last
// forecastDays and when, at that rate, the volume is DiskHigh full and
// full.
func forecast(vol []store.VolumeSample, today int64) string {
	var used []store.Sample
	for _, v := range vol {
		if v.Day >= today-forecastDays {
			used = append(used, store.Sample{Day: v.Day, Bytes: v.Used})
		}
	}
	if len(vol) == 0 {
		return ""
	}
	if len(used) < 3 || used[len(used)-1].Day-used[0].Day < minForecastSpan {
		return fmt.Sprintf("A forecast needs at least %d days of history; the history starts on %s.", minForecastSpan, dayText(vol[0].Day))
	}
	span := used[len(used)-1].Day - used[0].Day
	perDay := theilSen(used)
	trend := fmt.Sprintf("trend of the last %d days", span)
	// Less than 1 MiB a day is "not growing" (metadata, logs).
	if perDay < 1<<20 {
		return fmt.Sprintf("The used space is not growing (%s).", trend)
	}
	last := vol[len(vol)-1]
	text := fmt.Sprintf("Growing about %s per month (%s, prunes included).",
		formatBytes(int64(perDay*30.44)), trend)
	high := float64(last.Total)*DiskHigh - float64(last.Used)
	if high > 0 {
		text += fmt.Sprintf(" At this rate %d %% (prune gets tight) is reached %s", int(DiskHigh*100), when(high/perDay, today))
		text += fmt.Sprintf(" and the volume is full %s.", when(float64(last.Avail)/perDay, today))
	} else {
		text += fmt.Sprintf(" At this rate the volume is full %s.", when(float64(last.Avail)/perDay, today))
	}
	return text
}

// when describes a point in days from today: "around Mar 2027 (in about
// 4 months)".
func when(days float64, today int64) string {
	if days > 10*365 {
		return "in more than 10 years"
	}
	d := int64(math.Round(days))
	var in string
	switch {
	case d < 1:
		return "within a day"
	case d < 14:
		in = count(int(d), "day")
	case d < 60:
		in = count(int(math.Round(days/7)), "week")
	case d < 2*365:
		in = count(int(math.Round(days/30.44)), "month")
	default:
		in = count(int(math.Round(days/365.25)), "year")
	}
	date := store.DayTime(today + d)
	return "around " + date.Format("Jan 2006") + " (in about " + in + ")"
}

// count is "1 month", "4 months".
func count(n int, unit string) string {
	return strconv.Itoa(n) + " " + plural(n, unit, unit+"s")
}

// historyFrom is the first day the Storage page reads: the charts' year
// plus a margin, so the value at the start of the year is found although
// samples of that age are thinned to one per week or month. now must be
// in the time zone of the history (TZ).
func historyFrom(now time.Time) int64 { return store.Day(now) - chartDays - 31 }

// addGrowth fills the history part of the Storage page: d is the page
// computed by storage, hist the repositories' size history and vol the
// volume's.
func addGrowth(d *storageData, hist map[string][]store.Sample, vol []store.VolumeSample, today int64) {
	g := &growthData{Forecast: forecast(vol, today)}
	g.Volume = volumeChart(vol, today)

	// Users in legend order; those without a colour slot are one line,
	// as in the bar.
	var users []string
	class, size := map[string]string{}, map[string]string{}
	byUser := map[string][][]store.Sample{}
	for _, r := range d.Repos {
		u := r.Owner
		if d.classes[u] == "other-users" {
			u = "other users"
		}
		if _, ok := class[u]; !ok {
			users = append(users, u)
			class[u] = d.classes[r.Owner]
		}
		byUser[u] = append(byUser[u], hist[r.Path])
	}
	slices.SortFunc(users, func(a, b string) int {
		// "other users" last, the others alphabetically like the legend.
		return cmp.Or(cmp.Compare(b2i(a == "other users"), b2i(b == "other users")), cmp.Compare(a, b))
	})
	for _, p := range d.Parts {
		size[p.Name] = p.Size
	}
	var first int64
	g.Users, g.Rows, first = userLines(users, class, size, byUser, today)
	if len(vol) > 0 && (first == 0 || vol[0].Day < first) {
		first = vol[0].Day
	}
	if first > 0 {
		g.FirstDay = dayText(first)
	}
	for i := range d.Repos {
		s := hist[d.Repos[i].Path]
		d.Repos[i].Short, d.Repos[i].Long = growth(s, today, shortDays), growth(s, today, chartDays)
	}
	d.Growth = g
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
