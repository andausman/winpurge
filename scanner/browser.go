package scanner

import (
	"os"
	"path/filepath"
)

type browserDef struct {
	name  string
	cache string
}

// ScanBrowser finds cache directories for Chrome, Edge, Firefox, and Brave.
// History and cookies are never included — cache only.
func ScanBrowser() *Category {
	cat := &Category{
		ID:    CatBrowser,
		Label: "Browser Cache",
	}

	browsers := []browserDef{
		{
			name:  "Chrome",
			cache: expandEnv(`%LOCALAPPDATA%\Google\Chrome\User Data\Default\Cache`),
		},
		{
			name:  "Edge",
			cache: expandEnv(`%LOCALAPPDATA%\Microsoft\Edge\User Data\Default\Cache`),
		},
		{
			name:  "Brave",
			cache: expandEnv(`%LOCALAPPDATA%\BraveSoftware\Brave-Browser\User Data\Default\Cache`),
		},
	}

	for _, b := range browsers {
		info, err := os.Stat(b.cache)
		if err != nil {
			continue
		}
		size := dirSize(b.cache)
		if size == 0 {
			continue
		}
		cat.Items = append(cat.Items, FileEntry{
			Path:    b.cache,
			Name:    b.name + " Cache",
			Size:    size,
			ModTime: info.ModTime(),
			IsDir:   true,
		})
		cat.TotalSize += size
	}

	// Firefox organises its cache under per-profile directories.
	ffBase := expandEnv(`%APPDATA%\Mozilla\Firefox\Profiles`)
	if profiles, err := os.ReadDir(ffBase); err == nil {
		for _, p := range profiles {
			if !p.IsDir() {
				continue
			}
			cache2 := filepath.Join(ffBase, p.Name(), "cache2")
			info, err := os.Stat(cache2)
			if err != nil {
				continue
			}
			size := dirSize(cache2)
			if size == 0 {
				continue
			}
			cat.Items = append(cat.Items, FileEntry{
				Path:    cache2,
				Name:    "Firefox Cache (" + p.Name() + ")",
				Size:    size,
				ModTime: info.ModTime(),
				IsDir:   true,
			})
			cat.TotalSize += size
		}
	}

	return cat
}
