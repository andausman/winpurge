package scanner

import (
	"os"
	"path/filepath"
)

// ScanRecycle finds items in the Recycle Bin across all accessible drives.
func ScanRecycle() *Category {
	cat := &Category{
		ID:    CatRecycle,
		Label: "Recycle Bin",
	}

	for _, drive := range availableDrives() {
		scanRecycleBin(cat, filepath.Join(drive, "$Recycle.Bin"))
	}
	return cat
}

func scanRecycleBin(cat *Category, recycleBase string) {
	userDirs, err := os.ReadDir(recycleBase)
	if err != nil {
		return
	}
	for _, ud := range userDirs {
		if !ud.IsDir() {
			continue
		}
		entries, err := os.ReadDir(filepath.Join(recycleBase, ud.Name()))
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			// Each recycled item has two files: $Ixxxxxx (metadata) and $Rxxxxxx (content).
			// We count only $R files to avoid double-counting every deleted item.
			if len(name) < 2 || name[0] != '$' || name[1] != 'R' {
				continue
			}
			fullPath := filepath.Join(recycleBase, ud.Name(), name)
			info, err := e.Info()
			if err != nil {
				continue
			}
			size := info.Size()
			if e.IsDir() {
				size = dirSize(fullPath)
			}
			cat.Items = append(cat.Items, FileEntry{
				Path:    fullPath,
				Name:    name,
				Size:    size,
				ModTime: info.ModTime(),
				IsDir:   e.IsDir(),
			})
			cat.TotalSize += size
		}
	}
}
