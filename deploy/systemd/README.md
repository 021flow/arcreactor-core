# Demo startup with systemd

On WSL, start the distribution at boot with a task configured for your own user.

User lingering starts the systemd user manager at Ubuntu boot. Both services restart automatically on exit. The connector uses the locally managed tunnel in `~/.cloudflared/arc-core.yml`. Keep its credentials outside the repository.

To update the demo from the repository root in Ubuntu, run the following as the service owner.

```sh
go build -o ~/.local/bin/arc-core-demo.new ./cmd/arc-demo &&
mv ~/.local/bin/arc-core-demo.new ~/.local/bin/arc-core-demo &&
systemctl --user restart arc-core-demo
```

To inspect the deployment, run these checks.

```sh
loginctl show-user "$USER" -p Linger
systemctl --user status arc-core-demo arc-core-tunnel
journalctl --user -u arc-core-demo -u arc-core-tunnel -n 40
curl -fsS https://arcreactor-core.021flow.com/ | grep 'Arc Reactor Core'
```

Prefer `npm ci && npm run verify` followed by `bash scripts/deploy.sh` for a release with a backup. The canonical host is arcreactor-core.021flow.com. Retain the old hostname as an ingress alias. Check `bash scripts/health.sh` after a deployment or reboot. See [release operations](../../docs/release-operations.md).

## GitHub star count

The user timer `arc-core-stars.timer` runs a separate oneshot service every ten minutes. It uses the host's authenticated GitHub CLI to write only the star count and private flag to a local cache. The server accepts the cache path through `-github-cache`. No credential is passed to the browser. Failed refreshes preserve the last successful snapshot. Without the cache the link remains available and the count displays a dash.

Install both star units and the demo service under `~/.config/systemd/user/`, run `systemctl --user daemon-reload`, then `systemctl --user enable --now arc-core-stars.timer` and restart the demo. Check `/github.json` and the timer journal after changing repository visibility.

## Playground traffic

Run `bash scripts/stats.sh` for the last seven days, or pass a journal interval such as `today`. Counts show events by source, not unique people or successful posts. Share clicks include cancelled dialogs. Recognized utm_source labels take precedence over the referring site. Other referrers are grouped. No IP, user ID, session data or preset is recorded in the event message. Events respect GPC and Do Not Track. Journal retention depends on the host. CDN logs are separate.
