package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

const downloadsMinAge = 30 * 24 * time.Hour // files newer than this are not flagged

// ScanDownloads finds files in the user's Downloads folder older than downloadsMinAge.
// Installer files (.exe, .msi, .msix) receive a warning so the user can confirm
// they no longer need them before deleting.
func ScanDownloads() *Category {
	cat := &Category{
		ID:    CatDownloads,
		Label: "Downloads (old)",
	}

	dir := expandEnv(`%USERPROFILE%\Downloads`)
	entries, err := os.ReadDir(dir)
	if err != nil {
		cat.Err = err
		return cat
	}

	cutoff := time.Now().Add(-downloadsMinAge)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(cutoff) {
			continue
		}
		fullPath := filepath.Join(dir, e.Name())
		warning := ""
		if isInstaller(e.Name()) {
			warning = "Installer — confirm before deleting"
		}
		cat.Items = append(cat.Items, FileEntry{
			Path:    fullPath,
			Name:    e.Name(),
			Size:    info.Size(),
			ModTime: info.ModTime(),
			Warning: warning,
		})
		cat.TotalSize += info.Size()
	}
	return cat
}

func isInstaller(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".exe", ".msi", ".msix":
		return true
	}
	return false
}
