# gob-cli — Agent Guide

## Overview

gob-cli (Go Backups) is a scheduled backup daemon that rsyncs files from remote hosts and stores them as password-protected zip archives. Provides an optional authenticated web UI to browse and download archives. Runs on any Linux host with SSH key access to target machines.

## Architecture

```
gob-cli
├── main.go           # CLI entry: start|stop|status|version
├── daemon.go         # PID file management, SIGTERM handling
├── server.go         # HTTP server with auth + archive API + embedded Vue UI
├── ratelimit.go      # Per-IP sliding window rate limiter
├── config.go         # ~/.config/gob-cli/config.json loader
├── backup.go         # Core: rsync → SHA → zip → retention prune
├── scheduler.go      # Hourly ticker → run all enabled backups
├── ui/index.html     # Vue 3 status dashboard (embedded)
├── build.sh
└── go.mod
```

## Key Files

| File | Purpose |
|------|---------|
| `main.go` | CLI parsing, --daemon, --password, -port, --bind, --user, --rate-limit |
| `backup.go` | Sync source, compute SHA, create zip, enforce retention |
| `config.go` | JSON config file at `~/.config/gob-cli/config.json` |
| `server.go` | HTTP routes, basic auth, status/backups/download API |
| `ratelimit.go` | Per-IP sliding window (30 req/min default), respects X-Forwarded-For |
| `scheduler.go` | 1-hour ticker loop with config hot-reload |
| `daemon.go` | Fork + PID file + signal-based stop |

## Config Format

```json
{
  "backups": [
    {
      "name": "my-backup",
      "source": "host:/remote/path",
      "dest": "/local/dir",
      "method": "rsync",
      "password": "zip-encryption-password",
      "retention": 7,
      "schedule": "@hourly",
      "enabled": true
    }
  ]
}
```

Password resolution order: per-backup `password` > `--password` flag > `GOB_CLI_PASSWORD` env var.

## Backup Flow (per backup, per cycle)

1. Create temp dir
2. `rsync -a source dest.tmp` (or `cp -a` for local)
3. Skip if source is empty
4. SHA256 the file; skip if hash already exists in dest dir
5. `zip -P password -j archive.zip source` → `{name}_{timestamp}_{sha[:16]}.zip`
6. List all zips, dedup by SHA (keep newest per SHA), trim to retention count

## HTTP API & UI

When `-port` is set, gob-cli starts an HTTP server with:

| Endpoint | Description |
|----------|-------------|
| `GET /` | Vue 3 UI — browse backups, expand archives, download |
| `GET /api/status` | Server status + backup config summary |
| `GET /api/health` | Health check |
| `GET /api/backups` | All backups with archive lists |
| `GET /api/backups/{name}` | Archives for a specific backup |
| `GET /api/backups/{name}/{file}` | Download a zip archive |

**Auth**: HTTP Basic Auth when `--user` / `GOB_CLI_USER` is set.
**Rate limit**: 30 req/min per IP by default (`--rate-limit`), sliding window, respects `X-Forwarded-For`.

## Scheduler

- Runs immediately on start, then every 1 hour
- Config is reloaded from disk each cycle (hot-reload: edit config.json, no restart needed)
- Errors are logged per-backup (non-fatal)

## Daemon Management

- PID file: `/tmp/gob-cli.pid`
- Log file: `/tmp/gob-cli.log`
- `gob-cli start -daemon` forks and writes PID
- `gob-cli stop` sends SIGTERM
- `gob-cli status` checks PID + process liveness

## Deployment

```bash
# Build
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o gob-cli .

# Copy to target
scp gob-cli user@host:/usr/local/bin/gob-cli

# Systemd service with auth, UI, and rate limiting
cat > /etc/systemd/system/gob-cli.service << 'EOF'
[Unit]
Description=gob-cli backup daemon
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/gob-cli start -port 8080 -bind 0.0.0.0 -user admin
Restart=always
RestartSec=10
StandardOutput=append:/var/log/gob-cli.log
StandardError=append:/var/log/gob-cli.log

[Install]
WantedBy=multi-user.target
EOF

# Password via drop-in (safer than cmdline)
mkdir -p /etc/systemd/system/gob-cli.service.d
cat > /etc/systemd/system/gob-cli.service.d/password.conf << 'EOF'
[Service]
Environment=GOB_CLI_PASSWORD=your-secret
Environment=GOB_CLI_USER=admin
EOF

systemctl daemon-reload
systemctl enable --now gob-cli
```

## Known Caveats & Pitfalls

- **zip dependency**: Requires `zip` command on PATH. Install with `apt install zip` or equivalent. The `archive/zip` Go stdlib doesn't support encryption, so we shell out.
- **rsync over SSH**: Source host must be resolvable and SSH-configured (key auth) for the user running gob-cli.
- **Password in process args**: `--password` flag appears in `ps aux`. Safer: set `GOB_CLI_PASSWORD` env var via systemd Environment= or drop-in file.
- **Retention is by unique SHA, not by age**: If the file changes daily, you get up to N zips. If it never changes, you get 1 zip regardless of retention count.
- **Zip `-P` uses legacy PKWARE encryption**: This is NOT AES. It obfuscates but is cryptographically weak. For sensitive data, combine with filesystem-level encryption (LUKS, eCryptfs).
- **Rate limit is per-process, in-memory**: Restarting gob-cli resets all rate limit counters. Stale entries are purged every 5 minutes.
- **Rate limit keyed by IP**: Behind a proxy, `X-Forwarded-For` is respected. Without it, all traffic appears to come from the proxy IP and shares a single bucket.
- **Temp files**: `/tmp/gob-*` temp dirs are cleaned up each cycle via deferred `os.RemoveAll`. If gob-cli is SIGKILL'd during a backup cycle, stale temp dirs may remain.
- **No concurrent backup protection**: If two gob-cli instances run simultaneously (e.g. two systemd restarts overlapping), they may interfere via overlapping temp dirs or zip filenames. The PID file provides basic singleton protection for the daemon, but the foreground mode has no such guard.
- **Logs go to stdout/stderr**: In daemon mode, these are captured in `/tmp/gob-cli.log`. Set up logrotate for production use.
- **Bind to 0.0.0.0 exposes to network**: Use `-bind 127.0.0.1` (default) when only local access is needed. Use `-bind 0.0.0.0` + `-user` + firewall when exposing behind a reverse proxy.

## Adding a Feature

1. Add new fields to `BackupConfig` in `config.go`
2. Add handler in `main.go` for any new CLI flags
3. Wire into the backup loop in `backup.go` or `scheduler.go`
4. Update the JSON config schema in `README.md` and this file

## Testing

```bash
# Quick smoke test
mkdir -p ~/.config/gob-cli
cat > ~/.config/gob-cli/config.json << 'EOF'
{ "backups": [{"name": "test","source": "/etc/hostname","dest": "/tmp/gob-test","method": "copy","password": "test","retention": 3,"enabled": true}] }
EOF
gob-cli start   # runs one cycle then blocks (Ctrl+C)
ls /tmp/gob-test/
unzip -P test -t /tmp/gob-test/*.zip

# Test rate limit
gob-cli start -port 9999 -user admin -rate-limit 5
# In another shell:
for i in $(seq 1 8); do curl -s -u admin:yourpass -w " $i->%{http_code}" -o /dev/null http://127.0.0.1:9999/api/status; done
# Expect: 200 200 200 200 200 429 429 429
```
