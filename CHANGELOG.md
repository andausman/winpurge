# Changelog

All notable changes to WinPurge are documented here.

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).  
Versions follow [Semantic Versioning](https://semver.org/).

---

## [0.1.0] — 2026-06-23

### Added
- Interactive TUI: scan → overview → drill-down → confirm → purge → done
- Five scanners: Windows junk, node_modules, browser cache, downloads (>30 days), Recycle Bin
- Per-item review in drill-down view before any deletion
- Confirm screen with per-category navigation — press enter on any category to adjust individual items
- Disk Explorer (`v` key): full disk breakdown sorted by size; items cleanable by WinPurge marked `⊘`; press `c` to add any item to the clean list
- CLI mode: `winpurge scan`, `winpurge clean [--yes] [--dry-run] [--json]`
- `winpurge update` — checks GitHub releases for a newer version
- `winpurge --version`
- Admin detection: items requiring elevation are badge-labelled `[↑ Admin]` and excluded from non-elevated purges
- All deletions logged to `%APPDATA%\winpurge\purge.log`
- Locked files skipped automatically, never force-deleted

### Notes
- node_modules scanner searches common dev directories (not full drive scan) for speed
- Browser history and cookies are never touched — cache only
