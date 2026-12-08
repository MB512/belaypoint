# LAN only, HTTPS

BelayPoint is meant to be reached from your LAN only, never from the
internet, not even behind a reverse proxy.

## Network access

Every connection is checked **before** the TLS handshake. A connection
from outside the allowed networks is closed at once: no certificate, no
response.

| Mode | Allowed sources |
|---|---|
| Strict (`BELAYPOINT_LAN_ADDRESS` set, recommended) | the subnet of that address, plus loopback |
| Default (unset) | loopback and all private networks (`10/8`, `172.16/12`, `192.168/16`, IPv6 ULA and link-local) |
| Both | plus every network in `BELAYPOINT_ALLOW_CIDRS`, e.g. a VPN |

Requests that carry Cloudflare headers came through a tunnel and are
rejected and logged as a misconfiguration.

Publish the port on the NAS's LAN address only
(`192.168.1.10:8443:8443`). In default mode another container (e.g.
cloudflared, `172.18.0.x`) would count as private, hence strict mode.

**Synology and similar:** if the log shows dropped connections from
`172.x.0.1`, Docker replaced the client address. Run the container with
`network_mode: host` instead of `ports:` and `networks:`. Never allow the
gateway address.

## HTTPS with a local CA

BelayPoint speaks HTTPS only. On the first start it creates its own
certificate authority (valid 10 years) and a server certificate for the
LAN address and `BELAYPOINT_HOSTNAMES` (renewed yearly and when they
change).

- **Import the CA** once: download it from the login page (`/ca.crt`),
  compare its fingerprint with the one in the container log, import it.
  Renewals and a new LAN address then need nothing more.
- Or accept the browser's certificate exception, again after every
  renewal.
- Own certificate: put `custom.crt` and `custom.key` into `/config/tls/`.
- `docker compose exec belaypoint /app/belaypoint cert reset` issues a new
  server certificate at the next start, `cert reset --ca` also a new CA.

## Configuration

| Variable | Meaning |
|---|---|
| `BELAYPOINT_LAN_ADDRESS` | LAN address of the NAS with prefix, e.g. `192.168.1.10/24`: certificate name and allowlist |
| `BELAYPOINT_HOSTNAMES` | further names for the certificate, e.g. `nas.fritz.box,nas.local` |
| `BELAYPOINT_ALLOW_CIDRS` | additional allowed networks, e.g. `10.8.0.0/24` |
| `BELAYPOINT_LISTEN` | listen address, default `:8443` |

Internals: [Architecture](architecture.md#network-access).
