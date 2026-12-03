// Package heartbeat pings a healthchecks.io check (or any compatible
// service, e.g. a self-hosted Healthchecks or Uptime Kuma push monitor)
// while the vault is unsealed. Missing pings make the service alert: then
// BelayPoint is down, unreachable, or sealed, and scheduled maintenance
// does not run.
package heartbeat

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Sealer reports whether the vault is sealed (implemented by
// *vault.Vault).
type Sealer interface {
	Sealed() bool
}

// SendTimeout bounds one ping.
const SendTimeout = 15 * time.Second

// checkEvery is how often the sealed state is looked at, so the first ping
// after a login is sent within this time, not only after a full interval.
const checkEvery = 30 * time.Second

// Pinger sends the pings. Create it with New.
type Pinger struct {
	url      string
	interval time.Duration
	body     string
	vault    Sealer
	logger   *slog.Logger
	client   *http.Client
	now      func() time.Time

	// State of Run's goroutine only; no locking needed.
	last    time.Time // last successful ping
	pinged  bool      // last was set while unsealed without a seal since
	failing bool      // the last ping failed (logged once per outage)
}

// New returns a Pinger for the ping URL that pings every interval while
// vault is unsealed. body is sent with each ping (shown in the service's
// event log).
func New(pingURL string, interval time.Duration, body string, vault Sealer, logger *slog.Logger, now func() time.Time) *Pinger {
	return &Pinger{
		url: pingURL, interval: interval, body: body, vault: vault, logger: logger, now: now,
		client: &http.Client{Timeout: SendTimeout},
	}
}

// Run pings until ctx ends; call it once, in a goroutine.
func (p *Pinger) Run(ctx context.Context) {
	every := min(p.interval, checkEvery)
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		p.step(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// step pings if the vault is unsealed and a ping is due: right after an
// unseal, then every interval. While sealed nothing is sent.
func (p *Pinger) step(ctx context.Context) {
	if p.vault.Sealed() {
		p.pinged = false
		return
	}
	now := p.now()
	if p.pinged && now.Sub(p.last) < p.interval {
		return
	}
	if err := p.ping(ctx); err != nil {
		if !p.failing {
			p.logger.Warn("healthchecks: ping failed (logged once until it works again)", "err", err)
			p.failing = true
		}
		return
	}
	if p.failing {
		p.logger.Info("healthchecks: ping works again")
		p.failing = false
	}
	p.last, p.pinged = now, true
}

// ping sends one ping. The URL is not logged: its path (the check's UUID
// or ping key) is a secret.
func (p *Pinger) ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, SendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, strings.NewReader(p.body))
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	resp, err := p.client.Do(req)
	if err != nil {
		// The error text of net/http contains the URL; keep it out.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("ping request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("ping answered %s", resp.Status)
	}
	return nil
}
