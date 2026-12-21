# Clonis Discoverability & SEO Kit

Practical, copy-paste metadata and launch assets to make **Clonis** easy to find on GitHub, Google, Docker Hub, and self-hosted directories.

**Core Positioning:**
> Lightweight, simple, minimal Google Drive backup manager for Linux and Docker servers.

---

## 1. Keyword Map

Use these phrases naturally across the README, GitHub description, Docker Hub listing, landing page, and release notes. Avoid keyword stuffing.

| Intent | Keywords |
|---|---|
| **Primary** | lightweight Google Drive backup manager, minimal server backup tool, simple Google Drive backup Docker |
| **VPS / Self-Hosted** | self-hosted backup manager, VPS backup to Google Drive, automated Linux server backup, self-hosted Google Drive backup UI |
| **Docker** | Docker Compose Google Drive backup, backup Docker host to Google Drive, lightweight Go backup container |
| **Comparison / Alternatives** | simple alternative to Duplicati, rclone web UI alternative, minimal backup dashboard HTMX, zero-dependency Go backup tool |

---

## 2. GitHub Repository Settings

Go to **Settings / About (gear icon on repo homepage)** and set:

- **Description** (125 chars, well under GitHub's 350-char limit):
  ```text
  Lightweight, simple, minimal Google Drive backup manager for Linux & Docker servers. Go + HTMX, single binary, <50 MB RAM.
  ```

- **Topics** (up to 20):
  ```text
  backup
  google-drive
  google-drive-backup
  self-hosted
  docker
  docker-compose
  vps
  linux
  server-backup
  golang
  go
  htmx
  sqlite
  backup-manager
  cron
  minimal
  lightweight
  homelab
  automation
  ```

- **Website**: Link to your GitHub Pages landing page once published (e.g., `https://d4ve-p.github.io/clonis/`).
- **Social Preview Image**: Upload a crisp `1280x640` PNG under **Settings → Social preview** showing:
  - Clonis logo/name
  - Tagline: *"Lightweight Google Drive backup manager for servers."*
  - A clean screenshot of the minimal dashboard.

---

## 3. Docker Hub Listing (`yurianko/clonis`)

- **Short Description** (97 chars, under Docker Hub's 100-char limit — synced automatically via `.github/workflows/docker-hub-desc.yml`):
  ```text
  Lightweight, minimal Google Drive backup manager for Linux & Docker servers. Go + HTMX, <50MB RAM
  ```
- **Full Description**: Automatically synced from `README.md` on every push to `main` via `.github/workflows/docker-hub-desc.yml`.
- **Categories** (set in Docker Hub UI): `Infrastructure` / `Developer Tools` / `Backup & Recovery` (whichever Docker Hub currently offers).

---

## 4. Directory Submissions & Community Launch

### `awesome-selfhosted`
Wait until a stable `v0.2.0` release (most maintainers prefer stable over `-rc`), and verify the repo meets all inclusion rules (OSI/FSF license: **GPL-2.0**, clear install docs, active maintenance, screenshots).

Example entry format (check current repo guidelines before submitting):
```markdown
- [Clonis](https://github.com/d4ve-p/clonis) - Lightweight, minimal Google Drive backup manager for Linux and Docker servers with a Go + HTMX web dashboard, cron scheduling, and retention cleanup. ([Demo](...), [Source Code](https://github.com/d4ve-p/clonis)) `GPL-2.0` `Go/Docker`
```

### Reddit (`r/selfhosted`, `r/homelab`, `r/docker`, `r/golang`)
- **Suggested Title**:
  > Clonis — a lightweight, minimal Google Drive backup manager for VPS & Docker servers (Go + HTMX, <50 MB RAM)
- **Angle**: Focus on solving a real pain point — backing up selected directories from small VPS instances or homelab servers to Google Drive without maintaining brittle bash/rclone cron scripts or running a heavy backup suite. Mention GPL-2.0, zero-dependency Go binary + SQLite, and ask for feedback on RC v2.
- Always include a clean screenshot or short GIF of the dashboard.

### Hacker News (`Show HN`)
- **Suggested Title**:
  > Show HN: Clonis – Lightweight Google Drive backup manager for servers (Go, HTMX)
- **First Comment**: Keep it honest and technical — explain why you built it (VPS hopping, wanting a minimal UI over Google Drive API v3 without heavy frameworks or complex config), stack (`Go`, `HTMX`, pure-Go `modernc.org/sqlite`), current limitations (BYO Google OAuth credentials, zip archives without client-side encryption yet), and what's next.

### Product Hunt
- **Tagline** (≤60 chars):
  ```text
  Minimal Google Drive backup manager for Linux & Docker
  ```
- **Short Pitch**:
  > Clonis is an open-source, self-hosted backup manager built in Go and HTMX. Pick server folders, connect Google Drive, set a cron schedule and retention count, and run automated backups in under 50 MB of RAM.

### AlternativeTo
Submit Clonis as an open-source, self-hosted alternative to:
- **Duplicati** (lighter, simpler UI, Google Drive focused)
- **rclone** (adds a minimal web dashboard and built-in scheduler/retention)
- **Borgmatic / Restic** (when you specifically want browsable Google Drive zip archives with a web UI)

---

## 5. Lightweight Public Landing Page Strategy (GitHub Pages)

Google indexes dedicated static sites much better than raw GitHub READMEs alone. Keep the philosophy consistent — **zero heavy frameworks, one clean HTML file**:

1. Create a `gh-pages` branch or enable **GitHub Pages** from `/docs` (only if moving landing assets to a dedicated folder or branch so internal docs stay tidy).
2. Ship 3 static files:
   - `index.html`: Single-page marketing/docs sheet with hero tagline, dashboard screenshot, 3-step Docker Compose Quick Start, "Why Clonis?" comparison, FAQ with JSON-LD `SoftwareApplication` schema, and links to GitHub & Docker Hub.
   - `robots.txt`:
     ```text
     User-agent: *
     Allow: /
     Sitemap: https://d4ve-p.github.io/clonis/sitemap.xml
     ```
   - `sitemap.xml`:
     ```xml
     <?xml version="1.0" encoding="UTF-8"?>
     <urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
       <url>
         <loc>https://d4ve-p.github.io/clonis/</loc>
         <changefreq>monthly</changefreq>
         <priority>1.0</priority>
       </url>
     </urlset>
     ```
3. Submit the sitemap once in **Google Search Console**.

> **Important distinction:** `robots.txt` and `sitemap.xml` are useful for your **public landing page / GitHub Pages site**. They are **not** needed for the running Clonis backup manager app itself — the app runs behind a login on a private server and should stay `noindex` so search engines never index private dashboard instances.

---

## 6. Post-Release Discoverability Checklist

- [ ] Add a clean dashboard screenshot (e.g., `docs/dashboard.png`) and reference it in `README.md`.
- [ ] Set the GitHub repo description, topics, website, and social preview image.
- [ ] Verify `.github/workflows/docker-hub-desc.yml` succeeded and updated Docker Hub's short & full description.
- [ ] Verify the prerelease badge and binary archives (`static/` + `templates/` included) on the GitHub Release page for `v0.2.0-rc.1`.
- [ ] Note: `.goreleaser.yaml` pushes `yurianko/clonis:latest` on tag builds — review whether you want an RC tag to update `:latest` before pushing `v0.2.0-rc.1` (see notes in the release checklist).
- [ ] After `v0.2.0` stable ships, submit to `awesome-selfhosted`, AlternativeTo, and share on `r/selfhosted` / Show HN.
