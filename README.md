# Clonis

**A lightweight, simple, minimal Google Drive backup manager for Linux and Docker servers.**

[![Release](https://img.shields.io/github/v/release/d4ve-p/clonis?include_prereleases&style=flat-square)](https://github.com/d4ve-p/clonis/releases)
[![Docker Pulls](https://img.shields.io/docker/pulls/yurianko/clonis?style=flat-square)](https://hub.docker.com/r/yurianko/clonis)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Docker Arch](https://img.shields.io/badge/arch-amd64%20%7C%20arm64-2496ED?style=flat-square&logo=docker&logoColor=white)](https://hub.docker.com/r/yurianko/clonis)
[![License: GPL-2.0](https://img.shields.io/badge/license-GPL--2.0-blue?style=flat-square)](./LICENSE)

Clonis is a self-hosted, open-source backup manager built in **Go** and **HTMX**. Pick the server folders you care about from a clean web UI, connect your Google Drive, set a cron schedule and retention count, and let it run in under 50 MB of RAM — no heavy agents, no Node/React bundles, and no brittle shell scripts.

Built especially for **VPS hopping**, small homelabs, and Docker hosts where simplicity and low footprint matter.

---

## Features

- **Minimal Footprint** — Single Go binary with pure-Go SQLite (`modernc.org/sqlite`), no CGO, typically under 50 MB RAM.
- **Simple Web Dashboard** — Clean server-rendered UI powered by HTMX to browse folders, run manual backups, check logs, and edit settings.
- **Native Google Drive Integration** — Connects via Google Drive API v3 and organizes archives under `/Clonis/<SERVER_NAME>/`.
- **Automated Cron Scheduling & Retention** — Schedule recurring backups and automatically prune older archives by retention count.
- **Safe Read-Only Host Access** — Docker Compose mounts the host filesystem read-only (`:ro`) so backups never alter live files.
- **Multi-Arch Docker & Binary Releases** — Ready for `linux/amd64`, `linux/arm64`, and Windows binaries.

---

## Why Clonis?

| | **Clonis** | **Manual `rclone` + cron scripts** | **Heavy backup suites (e.g. Duplicati)** |
|---|---|---|---|
| **Setup complexity** | One `docker-compose.yaml` + OAuth keys | Write, test, and maintain scripts per VPS | Complex policies, agents, tuning |
| **Web UI** | Minimal Go + HTMX dashboard | None (CLI only) | Full-featured, heavier UI |
| **Resource usage** | Very low (<50 MB RAM) | Very low | Higher CPU/memory overhead |
| **Multi-server layout** | Automatic `/Clonis/<SERVER_NAME>/` | Manual folder conventions | Per-job repository setup |
| **Best for** | Simple, browsable Google Drive backups | Power users automating CLI pipelines | Complex enterprise/dedup workflows |

---

## Quick Start

### Option 1: Docker Compose (Recommended)

1. Download the Compose file:
   ```bash
   curl -o docker-compose.yaml https://raw.githubusercontent.com/d4ve-p/clonis/main/docker-compose.yaml
   ```

2. Edit `docker-compose.yaml` and set `SERVER_NAME`, `CLONIS_PASSWORD`, `APP_URL`, `GOOGLE_CLIENT_ID`, and `GOOGLE_CLIENT_SECRET`.

3. Start Clonis:
   ```bash
   docker compose up -d
   ```

4. Open `http://localhost:8080` (or your `APP_URL`), sign in with `CLONIS_PASSWORD`, and click **Connect Google Drive**.

> Your SQLite database, settings, logs, and OAuth token are stored in `./clonis_data` (mounted to `/config` inside the container via `DATA_DIR=/config`).

### Option 2: Single Binary

1. Download the archive for your OS/architecture from [GitHub Releases](https://github.com/d4ve-p/clonis/releases).
2. Extract it — keep `static/` and `templates/` in the same directory as the `clonis` binary.
3. Copy `.env.example` to `.env`, update the values (set `ROOT_FOLDER` to `/` or the directory you want to browse), and run:
   ```bash
   ./clonis
   ```

---

## Google Drive Setup

Clonis uses your own Google Cloud OAuth 2.0 credentials so you stay in control of access:

1. In [Google Cloud Console](https://console.cloud.google.com/), create a project and enable the **Google Drive API**.
2. Create an **OAuth 2.0 Client ID** (Application type: *Web application*).
3. Add this Authorized Redirect URI (matching your `APP_URL`):
   ```text
   <APP_URL>/drive/callback
   ```
   Example for local testing: `http://localhost:8080/drive/callback`.
4. Copy the **Client ID** and **Client Secret** into `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.

---

## Configuration

All settings are configured via environment variables (or a `.env` file when running the binary directly):

| Variable | Required | Default | Description |
|---|---|---|---|
| `PORT` | No | `8080` | HTTP port for the web dashboard. |
| `DATA_DIR` | No | `./clonis_data` | Directory where `clonis.db` is stored. Set to `/config` in Docker (pre-set by the image). |
| `ROOT_FOLDER` | No | `/hostfs` | Root directory exposed in the file browser and stripped from backup archive paths. |
| `CLONIS_PASSWORD` | Yes | `clonis_admin` | Dashboard login password. **Always change the default.** |
| `SERVER_NAME` | Yes | — | Subfolder name created inside Google Drive under `/Clonis/<SERVER_NAME>`. |
| `APP_URL` | Yes | `http://localhost:<PORT>` | Public base URL used for the Google OAuth callback (`<APP_URL>/drive/callback`). |
| `GOOGLE_CLIENT_ID` | Yes | — | Google Cloud OAuth 2.0 Client ID. |
| `GOOGLE_CLIENT_SECRET` | Yes | — | Google Cloud OAuth 2.0 Client Secret. |
| `TZ` | No | `UTC` | Container timezone used for cron schedules (e.g. `America/New_York`, `Asia/Jakarta`). |

---

## How It Works

1. **Server Namespace** — Creates `/Clonis/<SERVER_NAME>/` in Google Drive so multiple VPS instances never collide.
2. **Path Selection** — Browse your server filesystem from the web UI and register the folders you want backed up.
3. **Zip & Upload** — On schedule or on demand, Clonis compresses registered paths into a single `.zip` archive (stripping `ROOT_FOLDER` from entry paths), uploads it to Google Drive, and removes the temporary file.
4. **Retention Cleanup** — Automatically deletes older archives beyond your configured retention count.

---

## FAQ

**Is Clonis free and open source?**
Yes. Clonis is licensed under the [GPL-2.0](./LICENSE) license.

**How much RAM does Clonis use?**
It is written in Go with pure-Go SQLite and server-rendered HTMX templates, so idle memory usage is typically under 50 MB.

**Can I back up multiple VPS servers to the same Google Drive account?**
Yes. Give each server a unique `SERVER_NAME` (for example `hetzner-eu-1` and `do-sg-1`). Clonis stores each server's archives in its own `/Clonis/<SERVER_NAME>/` folder.

**How do I restore a backup?**
Download the `.zip` archive from `/Clonis/<SERVER_NAME>/` in Google Drive and unzip it on your target server.

**Should I expose Clonis directly to the internet?**
No. Run Clonis behind an HTTPS reverse proxy (such as Caddy, Nginx, or Traefik), bind the container port to `127.0.0.1:8080:8080`, and set a strong `CLONIS_PASSWORD`.

**Why does the Docker Compose file mount `/` as read-only?**
So you can browse and back up any server directory without modifying live host files. If you only want to back up a specific folder (like `/srv`), you can mount `/srv:/hostfs:ro` instead.

---

## Security Notes

- Always override `CLONIS_PASSWORD` — do not leave the fallback `clonis_admin` password enabled.
- Serve the dashboard over HTTPS via a reverse proxy so `APP_URL` and login traffic stay encrypted.
- The container runs as `root` by default so mounted `/hostfs:ro` directories with restricted permissions can still be backed up.

---

## Documentation & Release History

- [CHANGELOG.md](./CHANGELOG.md) — Release history and upcoming RC notes.
- [docs/DISCOVERABILITY.md](./docs/DISCOVERABILITY.md) — GitHub, Docker Hub, and search discoverability kit.

## License

Released under the [GNU General Public License v2.0](./LICENSE).
