# Configuration

Environment variables only. Changes take effect on restart.

## Full example

[`deploy/compose.example.yml`](../deploy/compose.example.yml): rest-server,
cloudflared and BelayPoint with every recommended setting.

## Mounts

| Mount | Content |
|---|---|
| `/repos` | the rest-server's data directory: repositories and `.htpasswd`, read-write. Mount the directory, not single files |
| `/config` | BelayPoint's own state: vault, database, TLS files, job logs, restic cache |

No Docker socket and no other mounts.

## User

Run BelayPoint as the user that owns the repository files, the same user
as the rest-server (`user: "1000:1000"`). Files written by `prune` must
stay usable for the rest-server. BelayPoint logs a warning when its user
does not match the owner of the repositories. A rest-server without
`user:` runs as root; then BelayPoint must run as `user: "0:0"`.

## Environment variables

| Variable | Meaning |
|---|---|
| `BELAYPOINT_LAN_ADDRESS` | LAN address of the NAS with prefix, e.g. `192.168.1.10/24`: certificate name and access allowlist (strict mode). Without it all private networks may connect, see [LAN only, HTTPS](access.md) |
| `BELAYPOINT_HOSTNAMES` | comma-separated host names for the certificate, e.g. `nas.fritz.box,nas.local` |
| `BELAYPOINT_ALLOW_CIDRS` | additional allowed networks, e.g. a VPN subnet `10.8.0.0/24` |
| `BELAYPOINT_LISTEN` | listen address, default `:8443` (HTTPS only) |
| `BELAYPOINT_REPOS_DIR` | repository root, default `/repos` |
| `BELAYPOINT_HTPASSWD` | default `<BELAYPOINT_REPOS_DIR>/.htpasswd` |
| `BELAYPOINT_CONFIG_DIR` | own state, default `/config` |
| `BELAYPOINT_MAX_JOBS` | maintenance jobs at the same time (disk load on the NAS), default `1` |
| `BELAYPOINT_LOCK_WAIT` | how long a job waits for other locks, default `30m` |
| `BELAYPOINT_SESSION_TTL` | session lifetime, default `8h` |
| `BELAYPOINT_NOTIFY_URL` | ntfy topic URL; empty disables notifications |
| `BELAYPOINT_NOTIFY_TOKEN` | optional ntfy access token |
| `BELAYPOINT_HEALTHCHECKS_URL` | healthchecks.io ping URL, pinged only while unsealed; empty disables it |
| `BELAYPOINT_HEALTHCHECKS_INTERVAL` | time between pings, default `5m`, at least `1m` |
| `BELAYPOINT_JOB_LOG_RETENTION` | delete job logs older than this, default `2160h` (90 days) |
| `BELAYPOINT_LOG_LEVEL` | `debug`, `info`, `warn`, `error` |
| `TZ` | time zone of schedules and of all times shown, e.g. `Europe/Berlin`; an unknown zone stops the start |

## Image

`ghcr.io/bit-engineering/belaypoint`.

| Tag | Meaning |
|---|---|
| `<major>.<minor>.<patch>`, `<major>.<minor>`, `latest` | releases |
| `dev` | untested build of `master`; the only tag until the first release |
