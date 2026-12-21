# Changelog

All notable changes to **Clonis** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

> **Versioning note for RC v2:** Existing git tags are `v0.1.0-rc1`, `v0.1.0`, and `v0.1.1`.
> This release candidate is prepared as **`v0.2.0-rc.1`** (the SemVer prerelease following `v0.1.1` while Clonis remains in `0.x` active development). If the maintainer prefers to tag this milestone as `v2.0.0-rc.1` instead, update the heading below and the git tag before publishing.

## [0.2.0-rc.1] - Unreleased

### Added
- Discoverability and launch kit in `docs/DISCOVERABILITY.md` (GitHub topics/description, Docker Hub listing copy, `awesome-selfhosted`/Reddit/HN/Product Hunt positioning, and GitHub Pages landing strategy).
- `CHANGELOG.md` to track release history and prepare for RC v2.
- Docker image `HEALTHCHECK` against `/login` (respects `PORT`) and `tzdata` package so cron schedules honor `TZ`.
- `.goreleaser.yaml` archive rules bundling `static/`, `templates/`, `README.md`, and `LICENSE` for standalone binary releases, stripped `-s -w` ldflags, OCI source/description labels, and `release.prerelease: auto`.
- Automated Docker Hub short description sync in `.github/workflows/docker-hub-desc.yml`.

### Changed
- Rewrote `README.md` for clarity and search discoverability: sharp tagline, concise feature list, "Why Clonis?" comparison, Docker Compose & single-binary Quick Start, accurate environment variable reference, FAQ, and badges.
- Updated `Dockerfile` to pin `alpine:3`, drop unused `sqlite` CLI package (Clonis uses pure-Go `modernc.org/sqlite`), and set `ENV DATA_DIR=/config` to match `VOLUME ["/config"]`.
- Updated `docker-compose.yaml` to set `DATA_DIR=/config` and `ROOT_FOLDER=/hostfs` explicitly and add `TZ` and reverse-proxy binding guidance.
- Updated `.env.example` with `DATA_DIR`, accurate defaults, comments, and corrected Docker `ROOT_FOLDER` value (`/hostfs` instead of `/rootfs`).
- Updated `.github/workflows/release.yml` to use `go-version-file: go.mod`.

### Fixed
- Fixed `ROOT_FOLDER` documentation mismatch in `.env.example` (`/rootfs` → `/hostfs`).
- Fixed missing `DATA_DIR=/config` and `ROOT_FOLDER=/hostfs` alignment between `Dockerfile`, `docker-compose.yaml`, and Go defaults.

## [0.1.1] - 2026-07-13

### Added
- Google Drive disconnect action from the dashboard.
- Mutex lock to prevent concurrent backup runs.

### Fixed
- Manual backup failures and leftover temporary zip files inside the container.
- Cleanup now removes only Clonis backup-related temp files.
- Removed invalid SQLite connection syntax issue.
- Tightened `/hostfs` prefix validation in the file browser.
- Fixed `retention_count` setting key typo.
- Fixed Google Drive URL/query injection issue.

## [0.1.0] - 2025-12-05

### Added
- Initial stable release of Clonis with Docker Compose deployment, Go + HTMX dashboard, cron scheduling, retention cleanup, and Google Drive API v3 integration.
- Documented `CLONIS_PASSWORD` environment variable.

## [0.1.0-rc1] - 2025-12-05

### Added
- Initial release candidate with default `PORT` (`8080`) fallback, pure-Go SQLite driver (`modernc.org/sqlite`), Dockerfile, and GoReleaser multi-arch build pipeline.

[0.2.0-rc.1]: https://github.com/d4ve-p/clonis/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/d4ve-p/clonis/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/d4ve-p/clonis/compare/v0.1.0-rc1...v0.1.0
[0.1.0-rc1]: https://github.com/d4ve-p/clonis/releases/tag/v0.1.0-rc1
