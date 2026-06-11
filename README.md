# gob-cli — Go Backups

Scheduled rsync + encrypted zip archiver daemon. Backs up files from remote hosts (or local paths) on a schedule, stores each unique content as a password-protected zip, and prunes old versions.

## Install

```bash
# Download from releases
curl -sSL https://github.com/javimosch/gob-cli/releases/latest/download/gob-cli-linux-amd64 -o /usr/local/bin/gob-cli
chmod +x /usr/local/bin/gob-cli

# Or build from source
git clone https://github.com/javimosch/gob-cli.git
cd gob-cli
./build.sh
```

## Quick Start

```bash
# Create a backup config
mkdir -p ~/.config/gob-cli
cat > ~/.config/gob-cli/config.json << 'EOF'
{
  "backups": [
    {
      "name": "my-env",
      "source": "myserver:/path/to/.env",
      "dest": "/home/user/gob-backups",
      "method": "rsync",
      "password": "my-secret",
      "retention": 7,
      "enabled": true
    }
  ]
}
EOF

# Run once (foreground)
gob-cli start

# Run as background daemon
gob-cli start -daemon

# Run with status UI on port 8080
gob-cli start -port 8080

# With master password (fallback for all backups)
gob-cli start -daemon -password 'master-pass'

# Or via env
export GOB_CLI_PASSWORD='master-pass'
gob-cli start -daemon
```

## Commands

| Command   | Description                   |
|-----------|-------------------------------|
| `start`   | Start backup daemon           |
| `stop`    | Stop daemon                   |
| `status`  | Check if daemon is running    |
| `version` | Show version                  |
| `help`    | Show help                     |

## Config

`~/.config/gob-cli/config.json`

```json
{
  "backups": [
    {
      "name": "my-env",
      "source": "server:/remote/path",
      "dest": "/home/user/gob-backups",
      "method": "rsync",
      "password": "zip-encryption-password",
      "retention": 7,
      "schedule": "@hourly",
      "enabled": true
    }
  ]
}
```

| Field       | Description                                   | Default     |
|-------------|-----------------------------------------------|-------------|
| `name`      | Display name for the backup                   | required    |
| `source`    | `host:path` (rsync over SSH) or `/local/path` | required    |
| `dest`      | Local directory for zip archives              | `~/gob-backups/<name>` |
| `method`    | `rsync` or `copy`                             | `rsync`     |
| `password`  | Per-backup zip encryption password            | (master)    |
| `retention` | Max unique versions to keep                   | `7`         |
| `schedule`  | `@hourly` (only supported value)              | `@hourly`   |
| `enabled`   | Toggle this backup on/off                     | `true`      |

Passwords are resolved in order: per-backup `password` > `--password` flag > `GOB_CLI_PASSWORD` env var.

## How It Works

1. Every hour, the scheduler checks each enabled backup
2. Rsync pulls the file from source to a temp directory
3. SHA256 is computed — if the content is new, a password-protected zip is created
4. Zips are named `{name}_{timestamp}_{sha[:16]}.zip`
5. Retention enforcement removes the oldest unique-SHA zips beyond the limit

## Requirements

- `rsync` (for remote sources over SSH)
- `zip` (for password-protected archives)
- SSH key access to remote hosts (for rsync over SSH)

## License

MIT
