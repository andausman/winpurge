// Package scanner finds and sizes cleanable items on the local disk.
// Each category of junk is handled by its own scanner function; the
// top-level Scan function runs them all concurrently.
package scanner

import "time"

// CategoryID is the stable identifier for a scan category.
// It is used as a map key in the TUI selection state.
type CategoryID string

// Category identifiers used throughout the application.
const (
	CatWindows     CategoryID = "windows"
	CatNodeModules CategoryID = "nodemodules"
	CatBrowser     CategoryID = "browser"
	CatDownloads   CategoryID = "downloads"
	CatRecycle     CategoryID = "recycle"
)

// FileEntry represents a single cleanable file or directory.
type FileEntry struct {
	Path          string
	Name          string
	Size          int64
	ModTime       time.Time
	IsDir         bool
	RequiresAdmin bool
	// Warning is a short human-readable note shown in the TUI (e.g. "Installer").
	Warning string
}

// Category groups related FileEntry items under a single label.
type Category struct {
	ID            CategoryID
	Label         string
	Items         []FileEntry
	TotalSize     int64
	RequiresAdmin bool
	Err           error
}

// ScanResult is returned by Scan and holds all discovered categories.
type ScanResult struct {
	Categories []*Category
	ScannedAt  time.Time
	Duration   time.Duration
	IsAdmin    bool
	TotalFound int64
}
