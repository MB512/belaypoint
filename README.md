# BelayPoint

**The anchor for your backups.** A small web app that manages a
[restic rest-server](https://github.com/restic/rest-server) from your LAN:

- users in `.htpasswd`
- repository maintenance: `forget`, `prune`, `check`, stale lock cleanup,
  on a schedule or by hand, with live logs
- disk usage, snapshot and lock overview per repository

BelayPoint is the companion of [StackBelay](https://github.com/MB512/stackbelay),
which backs up Docker Compose stacks to a rest-server in append-only mode.
Append-only clients can never delete their backups, so retention has to
happen on the server side. That is BelayPoint's job.

> Never climb without a belay. Never update without a backup.

## Design in short

- **LAN only.** Connections from outside the allowed networks are dropped
  before the TLS handshake. Not meant to be exposed to the internet, not even
  behind a reverse proxy.
- **Sealed after every start.** Repository passwords are stored encrypted;
  the key comes from your admin password and exists only in memory. Disk
  access to the NAS is not enough to read your backups.
- **No host access.** No Docker socket, no extra containers. One container,
  two mounts: the rest-server's data directory and BelayPoint's own state.
- **HTTPS with its own local CA.** Import the CA into your browser once, or
  accept the certificate exception.

Details: [`docs/architecture.md`](docs/architecture.md) and
[`docs/security.md`](docs/security.md).

## Quick start

Run BelayPoint next to your rest-server, pointed at the same data
directory and as the same user. Replace the paths, the user and the
NAS's LAN address (`192.168.1.10` here) with yours:

```yaml
services:
  belaypoint:
    image: ghcr.io/mb512/belaypoint:dev  # built from master, no release yet
    user: "1000:1000"                    # owner of the repository files
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    tmpfs: [/tmp]
    mem_limit: 512m
    memswap_limit: 512m                  # same as mem_limit: secrets never swap
    environment:
      BELAYPOINT_LAN_ADDRESS: "192.168.1.10/24"
      TZ: Europe/Berlin
      # Notifications via ntfy (token only for protected topics):
      # BELAYPOINT_NOTIFY_URL: "https://ntfy.sh/your-secret-topic"
      # BELAYPOINT_NOTIFY_TOKEN: "tk_..."
      # healthchecks.io ping, sent only while unsealed:
      # BELAYPOINT_HEALTHCHECKS_URL: "https://hc-ping.com/your-check-uuid"
      # BELAYPOINT_HEALTHCHECKS_INTERVAL: "5m"
    volumes:
      - /volume1/restic:/repos           # the rest-server's data directory
      - ./belaypoint:/config
    ports:
      - "192.168.1.10:8443:8443"
    restart: unless-stopped
```

Then:

1. `docker compose up -d` and `docker compose logs belaypoint`: the log
   shows the setup code and the fingerprint of the local CA.
2. Open `https://192.168.1.10:8443`, enter the setup code and choose the
   admin password. That password unseals BelayPoint after every restart.

All options: "Configuration" in [`docs/architecture.md`](docs/architecture.md);
a full example with rest-server and cloudflared:
[`deploy/compose.example.yml`](deploy/compose.example.yml).

## Status

Early design phase, no release yet.

## License

[MIT](LICENSE)
