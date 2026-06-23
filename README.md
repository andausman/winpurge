# WinPurge

**Free up space, instantly.**

WinPurge is a fast, open-source disk cleaner for Windows with an interactive terminal UI. It finds temp files, browser caches, old downloads, node_modules, and more — shows you exactly what it found, lets you review everything before deleting, and purges in seconds.

No installer. No upsells. No registry changes. A single `.exe`.

---

## Quick start

Download `winpurge.exe` from the [latest release](https://github.com/andausman/winpurge/releases/latest) and run it.

```
winpurge.exe
```

That's it. The interactive TUI opens, scans your disk, and walks you through the rest.

---

## What it scans

| Category | What it finds |
|---|---|
| Windows Junk | `%TEMP%`, Prefetch, thumbcache, minidumps |
| node_modules | Orphaned JS project folders |
| Browser Cache | Chrome, Edge, Firefox, Brave |
| Downloads (old) | Files in Downloads older than 30 days |
| Recycle Bin | Everything in `$Recycle.Bin` |

---

## TUI controls

### Overview screen
| Key | Action |
|---|---|
| `↑ ↓` | Navigate categories |
| `space` | Select / deselect category |
| `enter` | Drill into category to review individual items |
| `a` | Select all categories |
| `d` | Open confirm screen → purge |
| `v` | Open Disk Explorer (see what's taking space) |
| `s` | Re-scan |
| `q` | Quit |

### Disk Explorer (`v`)
Shows your full disk sorted by size — everything, not just junk. Items WinPurge can clean are marked with `⊘`.

| Key | Action |
|---|---|
| `enter` | Drill into directory |
| `c` | Add item to clean list |
| `backspace / esc` | Go back |

### Confirm screen
Before any deletion, you see exactly what will be purged. Navigate between categories and press `enter` to review and adjust individual items.

| Key | Action |
|---|---|
| `↑ ↓` | Navigate categories |
| `enter` | Review / adjust items in category |
| `d` | Confirm and purge |
| `esc` | Go back |

---

## CLI mode

```
winpurge scan                       # scan and print report
winpurge scan --json                # output as JSON
winpurge clean                      # scan + prompt to confirm
winpurge clean --yes                # no prompt
winpurge clean --dry-run            # simulate, no deletion
winpurge update                     # check for a newer version
winpurge --version                  # print version
```

---

## Safety

- **Default is read-only** — nothing is deleted until you explicitly confirm
- Locked files (in use) are skipped, not force-deleted
- `node_modules` is only flagged if a `package.json` exists in the parent
- Browser history and cookies are never touched
- Installer files (`.exe`, `.msi`) in Downloads get a warning badge
- All deletions are logged to `%APPDATA%\winpurge\purge.log`

---

## Building from source

Requires Go 1.21+.

```
git clone https://github.com/andausman/winpurge
cd winpurge
go build -o winpurge.exe .
```

---

## License

MIT — see [LICENSE](LICENSE).
