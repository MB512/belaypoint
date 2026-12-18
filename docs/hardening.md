# Hardening

BelayPoint is the one component that can delete backup data. Its
compromise means losing backups, so it is protected more strictly than
the clients (see [Security model](security.md)).

## rest-server: append-only and private repositories

```yaml
services:
  rest-server:
    image: restic/rest-server
    user: "1000:1000"
    environment:
      OPTIONS: "--append-only --private-repos"
    volumes:
      - /volume1/restic:/data
```

- `--append-only`: clients can add snapshots but never delete or rewrite
  them. A compromised client (e.g. a host running
  [StackBelay](https://github.com/bit-engineering/stackbelay)) cannot destroy its
  own backups. Retention then happens only through BelayPoint, which works
  on the files directly and never goes through the rest-server.
- `--private-repos`: each user only reaches repositories below
  `/<user>/`. Give every client host its own user (see
  [rest-server users](users.md)).
- `user:` the same as BelayPoint's, so files written by `prune` stay
  usable for the rest-server.

## Container

Add these settings to the minimal compose file from the README:

```yaml
  belaypoint:
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    tmpfs: [/tmp]
    mem_limit: 512m
    memswap_limit: 512m     # same as mem_limit: secrets never land in swap
    ulimits:
      core: 0               # no core dumps with secrets in them
```

## Network

- **Strict mode:** set `BELAYPOINT_LAN_ADDRESS`, so only your LAN subnet
  may connect, not every private network (see [LAN only, HTTPS](access.md)).
- Publish the port on the NAS's LAN address only, never on `0.0.0.0`.
- If the rest-server is reachable through a tunnel (e.g. cloudflared),
  keep BelayPoint **off the tunnel's Docker network**: give it its own
  network, as in [`deploy/compose.example.yml`](../deploy/compose.example.yml).
- Never put BelayPoint behind a reverse proxy or expose it to the
  internet. It does not support proxies on purpose.
- Import the local CA after comparing its fingerprint with the log, so a
  changed certificate stands out.

## Passwords

- Choose a strong admin password and keep it in a password manager: it
  protects every repository password, and there is no recovery.
- Keep the repository passwords somewhere outside the NAS too. Without
  them nobody, BelayPoint included, can read the backups.
- Use **Seal now** when you are done, if scheduled maintenance can wait
  until the next login.

## Notifications

On a public ntfy server anyone who knows the topic can read the messages.
Use a long, random topic or a protected one with `BELAYPOINT_NOTIFY_TOKEN`.
