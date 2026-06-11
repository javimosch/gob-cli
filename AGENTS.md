# gob-cli — Agent Guide

## Overview

gob-cli (Go Backups) is a scheduled backup daemon that rsyncs files from remote hosts and stores them as password-protected zip archives. Runs on any Linux host with SSH key access to target machines.

## Architecture

```
gob-cli
├── main.go           # CLI entry: start|stop|status|version
├── daemon.go         # PID file management, SIGTERM handling
├── server.go         # Optional HTTP status API (+ embedded Vue UI)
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
| `main.go` | CLI parsing, --daemon, --password, -port |
| `backup.go` | Sync source, compute SHA, create zip, enforce retention |
| `config.go` | JSON config file at `~/.config/gob-cli/config.json` |
| `scheduler.go` | 1-hour ticker loop |
| `daemon.go` | Fork + PID file + signal-based stop |
| `server.go` | `/api/status`, `/api/health` + embedded Vue UI |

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

# Systemd service (optional)
cat > /etc/systemd/system/gob-cli.service << 'EOF'
[Unit]
Description=gob-cli backup daemon
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/gob-cli start -password 'YOUR_PASSWORD'
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now gob-cli
```

## Known Caveats & Pitfalls

- **zip dependency**: Requires `zip` command on PATH. Install with `apt install zip` or equivalent. The `archive/zip` Go stdlib doesn't support encryption, so we shell out.
- **rsync over SSH**: Source host must be resolvable and SSH-configured (key auth) for the user running gob-cli.
- **Password in process args**: `--password` flag appears in `ps aux`. Safer: set `GOB_CLI_PASSWORD` env var, or put passwords in the config file (config is mode 0644, not restricted — consider chmod 600 for single-user systems).
- **Retention is by unique SHA, not by age**: If the file changes daily, you get up to N zips. If it never changes, you get 1 zip regardless of retention count.
- **Zip `-P` uses legacy PKWARE encryption**: This is NOT AES. It obfuscates but is cryptographically weak. For sensitive data, combine with filesystem-level encryption (LUKS, eCryptfs).
- **Temp files**: `/tmp/gob-*` temp dirs are cleaned up each cycle via deferred `os.RemoveAll`. If gob-cli is SIGKILL'd during a backup cycle, stale temp dirs may remain.
- **No concurrent backup protection**: If two gob-cli instances run simultaneously (e.g. two systemd restarts overlapping), they may interfere via overlapping temp dirs or zip filenames. The PID file provides basic singleton protection for the daemon, but the foreground mode has no such guard.
- **Logs go to stdout/stderr**: In daemon mode, these are captured in `/tmp/gob-cli.log`. Set up logrotate for production use.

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
```
