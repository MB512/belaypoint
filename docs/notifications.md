# Notifications

![Settings page with notification switches](images/settings.png)

## ntfy

With `BELAYPOINT_NOTIFY_URL` set, BelayPoint sends messages to an
[ntfy](https://ntfy.sh) topic (or anything that accepts the same webhook).
Each event can be switched off on the **Settings** page; **Send test
notification** checks the setup.

| Event | When | Priority |
|---|---|---|
| failed | a maintenance job failed, was refused or interrupted; a scheduled run was skipped | high |
| attention | "Needs attention" on the overview changed | high |
| sealed | BelayPoint started and waits for the admin password | high |
| forget | snapshots removed and kept | low |
| prune | space freed and remaining | low |

A scheduled maintenance run sends one message, not one per step.
Messages contain repository names, counts, sizes and error texts, never
passwords. On a public ntfy server anyone who knows the topic can read
them: use a long, random topic or a protected one with a token.

## Healthchecks

With `BELAYPOINT_HEALTHCHECKS_URL` set, BelayPoint pings
[healthchecks.io](https://healthchecks.io) (or a self-hosted Healthchecks)
**only while unsealed**. The check goes down whenever scheduled maintenance
cannot run: BelayPoint stopped, offline or sealed after a restart.

Set the check's period to the interval, and its grace time long enough to
cover a restart until you log in.

## Configuration

```yaml
    environment:
      BELAYPOINT_NOTIFY_URL: "https://ntfy.sh/your-secret-topic"
      BELAYPOINT_NOTIFY_TOKEN: "tk_..."           # only for protected topics
      BELAYPOINT_HEALTHCHECKS_URL: "https://hc-ping.com/your-check-uuid"
```

| Variable | Meaning |
|---|---|
| `BELAYPOINT_NOTIFY_URL` | ntfy topic URL; empty: no notifications |
| `BELAYPOINT_NOTIFY_TOKEN` | ntfy access token |
| `BELAYPOINT_HEALTHCHECKS_URL` | ping URL; empty: off |
| `BELAYPOINT_HEALTHCHECKS_INTERVAL` | time between pings, default `5m`, at least `1m` |

Internals: [Architecture](architecture.md#notifications).
