# BelayPoint

> The anchor for your backups.

Self-hosted web app that manages a
[restic rest-server](https://github.com/restic/rest-server) from your LAN:
its users and the maintenance of its repositories (`forget`, `prune`,
`check`), which append-only clients cannot do themselves.

![BelayPoint overview](docs/images/overview.png)

## Quick start

Run BelayPoint next to your rest-server, on the same data directory and
as the same user. Replace paths, user and LAN address (`192.168.1.10`)
with yours:

```yaml
services:
  belaypoint:
    image: ghcr.io/bit-engineering/belaypoint:0.1
    restart: unless-stopped
    user: "1000:1000"
    environment:
      BELAYPOINT_LAN_ADDRESS: "192.168.1.10/24"
    volumes:
      - /volume1/restic:/repos
      - ./belaypoint:/config
    ports:
      - "192.168.1.10:8443:8443"
```

```sh
docker compose up -d
docker compose logs belaypoint
```

The log shows a setup code and the fingerprint of the local CA. Open
`https://192.168.1.10:8443`, enter the code and choose the admin password:
it unseals BelayPoint after every restart. Then apply the container
settings from [Hardening](docs/hardening.md#container).

Releases are tagged `v0.1.0` and published as the image tags `0.1.0`,
`0.1` and `latest`; `dev` is built from `master`.

## Features

- [**Repository maintenance**](docs/maintenance.md): retention policy with
  preview, `forget`, `prune`, `check` and stale lock cleanup, on a
  schedule or by hand, with live logs.
- [**Overview**](docs/overview.md): what needs attention, last backup,
  snapshots and maintenance state of every repository.
- [**Storage**](docs/storage.md): disk usage per user and repository,
  growth over time and a forecast for the volume.
- [**rest-server users**](docs/users.md) in `.htpasswd`: add, reset,
  remove.
- [**Sealed vault**](docs/vault.md): repository passwords are encrypted
  with your admin password; disk access to the NAS is not enough to read
  your backups.
- [**LAN only, HTTPS**](docs/access.md): connections from outside are
  dropped before the TLS handshake; its own local CA.
- [**Notifications**](docs/notifications.md) through ntfy, plus a
  healthchecks.io ping.

## Limits and guarantees

- **One admin, LAN only.** BelayPoint serves one rest-server on your LAN;
  connections from outside are dropped before the TLS handshake.
- **The vault is a cache, not the source of truth.** Repository passwords
  are encrypted with your admin password and stored in `/config/vault.json`,
  but the passwords themselves live in your password manager. There is no
  recovery: a lost admin password means a fresh setup and re-entering every
  repository password ([vault](docs/vault.md)).
- **Maintenance can delete backups.** `forget` and `prune` are the only
  operations that remove data, they run only while BelayPoint is unsealed,
  and every run is in the job log and the audit log.
- **No offsite copies yet.** Repositories exist in exactly one place;
  replicate them yourself (e.g. `restic copy`) until offsite targets land.
- **Tested end to end in CI:** every push runs the unit tests with `-race`
  plus an `init → backup → forget → prune → check` cycle against a real
  restic repository.

## Documentation

[Configuration](docs/configuration.md) ·
[Hardening](docs/hardening.md) ·
[Architecture](docs/architecture.md) ·
[Security model](docs/security.md) ·
[Development](docs/development.md)

Planned features, bugs and design discussions:
[GitHub issues](https://github.com/bit-engineering/belaypoint/issues).

## Related projects

- [restic](https://restic.net): the backup program BelayPoint drives
- [rest-server](https://github.com/restic/rest-server): the server
  BelayPoint manages
- [StackBelay](https://github.com/bit-engineering/stackbelay): backs up Docker
  Compose stacks to a rest-server in append-only mode, the client-side
  half

## License

[MIT](LICENSE)
