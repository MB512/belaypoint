package heartbeat

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeVault struct{ sealed bool }

func (f *fakeVault) Sealed() bool { return f.sealed }

type fakeHC struct {
	mu     sync.Mutex
	bodies []string // successful pings
	status int      // answer with this status instead of 200
}

func (f *fakeHC) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.status != 0 {
		w.WriteHeader(f.status)
		return
	}
	if r.Method == http.MethodPost && r.URL.Path == "/ping/uuid" {
		f.bodies = append(f.bodies, string(body))
	}
}

func (f *fakeHC) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.bodies)
}

func TestStep(t *testing.T) {
	hc := &fakeHC{}
	srv := httptest.NewServer(hc)
	defer srv.Close()

	v := &fakeVault{sealed: true}
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	var logs strings.Builder
	p := New(srv.URL+"/ping/uuid", 5*time.Minute, "BelayPoint test", v,
		slog.New(slog.NewTextHandler(&logs, nil)), func() time.Time { return now })
	ctx := context.Background()

	steps := []struct {
		name    string
		advance time.Duration
		sealed  bool
		status  int
		want    int // pings received so far
	}{
		{"sealed at start: no ping", 0, true, 0, 0},
		{"unsealed: ping at once", 30 * time.Second, false, 0, 1},
		{"not due yet", time.Minute, false, 0, 1},
		{"due after the interval", 4 * time.Minute, false, 0, 2},
		{"sealed: no ping even when due", 10 * time.Minute, true, 0, 2},
		{"unsealed again: ping at once", 30 * time.Second, false, 0, 3},
		{"failed ping is retried on the next step", 5 * time.Minute, false, http.StatusInternalServerError, 3},
		{"retry", 30 * time.Second, false, 0, 4},
	}
	for _, s := range steps {
		now = now.Add(s.advance)
		v.sealed = s.sealed
		hc.mu.Lock()
		hc.status = s.status
		hc.mu.Unlock()
		p.step(ctx)
		if got := hc.count(); got != s.want {
			t.Fatalf("%s: %d pings, want %d", s.name, got, s.want)
		}
	}
	if hc.bodies[0] != "BelayPoint test" {
		t.Errorf("body = %q", hc.bodies[0])
	}
	if strings.Contains(logs.String(), "uuid") {
		t.Errorf("log contains the ping URL:\n%s", logs.String())
	}
	if strings.Count(logs.String(), "ping failed") != 1 || !strings.Contains(logs.String(), "works again") {
		t.Errorf("log:\n%s", logs.String())
	}
}

func TestPingErrorHidesURL(t *testing.T) {
	// Nothing listens on this port of the loopback address.
	p := New("http://127.0.0.1:1/ping/secret-uuid", time.Minute, "", &fakeVault{}, nil, time.Now)
	err := p.ping(context.Background())
	if err == nil || strings.Contains(err.Error(), "secret-uuid") {
		t.Errorf("err = %v", err)
	}
}

func TestRunStopsWithContext(t *testing.T) {
	hc := &fakeHC{}
	srv := httptest.NewServer(hc)
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	p := New(srv.URL+"/ping/uuid", time.Hour, "", &fakeVault{}, slog.New(slog.NewTextHandler(io.Discard, nil)), time.Now)
	done := make(chan struct{})
	go func() { p.Run(ctx); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	for hc.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	if hc.count() != 1 {
		t.Errorf("%d pings, want 1 (immediately on start while unsealed)", hc.count())
	}
}
