package scanner

import (
	"os"
	"path/filepath"
)

// ScanWindows finds temporary files, caches, and crash dumps left by Windows.
// Paths requiring administrator access are included only when isAdmin is true.
func ScanWindows(isAdmin bool) *Category {
	cat := &Category{
		ID:    CatWindows,
		Label: "Windows Junk",
	}

	tempPaths := []string{
		expandEnv(`%TEMP%`),
		expandEnv(`%WINDIR%\Temp`),
		expandEnv(`%LOCALAPPDATA%\Temp`),
		expandEnv(`%WINDIR%\Prefetch`),
	}
	for _, p := range tempPaths {
		addDirEntries(cat, p, false)
	}

	// Thumbnail database files created by Windows Explorer.
	thumbDir := expandEnv(`%LOCALAPPDATA%\Microsoft\Windows\Explorer`)
	if entries, err := os.ReadDir(thumbDir); err == nil {
		for _, e := range entries {
			matched, _ := filepath.Match("thumbcache_*.db", e.Name())
			if !matched {
				continue
			}
			fullPath := filepath.Join(thumbDir, e.Name())
			info, err := e.Info()
			if err != nil {
				continue
			}
			cat.Items = append(cat.Items, FileEntry{
				Path:    fullPath,
				Name:    e.Name(),
				Size:    info.Size(),
				ModTime: info.ModTime(),
			})
			cat.TotalSize += info.Size()
		}
	}

	// Crash dump files — require admin to delete.
	if info, err := os.Stat(expandEnv(`%WINDIR%\MEMORY.DMP`)); err == nil {
		dmpPath := expandEnv(`%WINDIR%\MEMORY.DMP`)
		cat.Items = append(cat.Items, FileEntry{
			Path:          dmpPath,
			Name:          "MEMORY.DMP",
			Size:          info.Size(),
			ModTime:       info.ModTime(),
			RequiresAdmin: true,
		})
		cat.TotalSize += info.Size()
	}
	addDirEntriesAdmin(cat, expandEnv(`%WINDIR%\Minidump`))

	// Windows Update download cache — admin only.
	if isAdmin {
		addDirEntries(cat, expandEnv(`%WINDIR%\SoftwareDistribution\Download`), true)
	}

	return cat
}

// addDirEntries appends every direct child of dir to cat as a FileEntry.
func addDirEntries(cat *Category, dir string, requiresAdmin bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		fullPath := filepath.Join(dir, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		size := info.Size()
		if e.IsDir() {
			size = dirSize(fullPath)
		}
		cat.Items = append(cat.Items, FileEntry{
			Path:          fullPath,
			Name:          e.Name(),
			Size:          size,
			ModTime:       info.ModTime(),
			IsDir:         e.IsDir(),
			RequiresAdmin: requiresAdmin,
		})
		cat.TotalSize += size
	}
}

// addDirEntriesAdmin is addDirEntries with RequiresAdmin forced to true.
func addDirEntriesAdmin(cat *Category, dir string) {
	addDirEntries(cat, dir, true)
}
