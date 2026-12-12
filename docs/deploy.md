# Deploy: status

## Deploying

`<secondary-host>` is the status box's SSH login (see the private deploy notes).

```sh
scp gatus.yaml <secondary-host>:~/openpak-status/gatus.yaml
scp openpak-status.container <secondary-host>:~/.config/containers/systemd/
ssh <secondary-host> 'systemctl --user daemon-reload && systemctl --user restart openpak-status'
```

Two things about that host, both discovered the hard way:

- **Docker Hub is unreachable from it** — `registry-1.docker.io` times out,
  while ghcr and quay answer normally. The image comes from
  `ghcr.io/twin/gatus`.
- **podman is 4.9**, where the `AddHost=` quadlet key does not exist yet. Hence
  `PodmanArgs=--add-host=…`. An `apt full-upgrade` will not change this;
  Ubuntu 24.04 ships 4.9.

## Two processes, and which one is public

| Port | Process | Reachable from |
| --- | --- | --- |
| 8450 | `statuspage` — the OpenPak-branded page and `/api/status` | the internet, via the tunnel |
| 8460 | Gatus — the checker, its scheduling, retries and history | localhost only |

**Live at `status.openpak.org`.** The tunnel on that host is token-managed, so
its routes live in the Cloudflare dashboard rather than on disk; the public
hostname points at `http://localhost:8450`. If the page ever shows Gatus's own
dashboard instead of this one, the tunnel is pointed at the checker.

## Building the page

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o statuspage ./cmd/statuspage
scp statuspage <secondary-host>:~/openpak-status/statuspage
scp openpak-statuspage.service <secondary-host>:~/.config/systemd/user/
ssh <secondary-host> 'systemctl --user daemon-reload && systemctl --user restart openpak-statuspage'
```

A plain binary and a systemd user unit rather than a container: the deploy host
cannot reach Docker Hub, and this needs nothing an image would provide.

## Placement

The status page runs on Draughts, deliberately not on the production box: a status page on the machine it watches reports "up" right until it cannot report at all. Gatus does the monitoring and stays private; `cmd/statuspage` renders what it found.

## Discord live dashboard

`statuspage` can maintain a single live-updating embed in a Discord channel via an incoming webhook. Because it runs on Draughts alongside the status page, the Discord channel still flips to degraded/down even if the main production box is completely unreachable.

Create a webhook in the target Discord channel (Channel Settings → Integrations → Webhooks), then place its URL in `~/openpak-status/discord.env` on `<secondary-host>` (mode `0600`, outside git):

```sh
DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/<id>/<token>
```

Optional overrides:

- `DISCORD_MESSAGE_ID` — pin an existing webhook message ID instead of auto-creating one.
- `DISCORD_STATE_FILE` — path where the auto-created message ID is stored across restarts (defaults to `$STATE_DIRECTORY/discord-message-id` under systemd).
- `DISCORD_STATUS_URL` — public link on the embed title (defaults to `https://status.openpak.org`).
- `DISCORD_HEARTBEAT` — how often to refresh the message when nothing changed (defaults to `5m`; `0` updates only on state changes).

State changes push immediately (within the 20 s refresh cycle). If the dashboard message is deleted in Discord, `statuspage` creates a replacement automatically. Restart `openpak-statuspage` after creating `discord.env`.
