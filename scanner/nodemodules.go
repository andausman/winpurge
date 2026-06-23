package scanner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	nodeModulesScanTimeout = 30 * time.Second
	nodeModulesMaxDepth    = 6
	// nodeModulesRecentCutoff flags node_modules modified within this window as "recently used".
	nodeModulesRecentCutoff = 6 * 30 * 24 * time.Hour // ~6 months
)

// skipDirs are directory names never recursed into during a node_modules scan.
// They are either system directories or directories that cannot contain projects.
var skipDirs = map[string]bool{
	"AppData":                   true,
	"node_modules":              true, // handled explicitly; don't recurse further
	"vendor":                    true,
	".git":                      true,
	"$Recycle.Bin":              true,
	"System Volume Information": true,
	"Windows":                   true,
	"Program Files":             true,
	"Program Files (x86)":       true,
	"ProgramData":               true,
}

// defaultScanRoots returns directories where developers typically keep projects.
// We scan specific named directories rather than drive roots to stay under 15 seconds.
func defaultScanRoots() []string {
	candidates := []string{
		`C:\code`,
		`C:\projects`,
		`C:\dev`,
		`C:\src`,
		`C:\work`,
		expandEnv(`%USERPROFILE%\code`),
		expandEnv(`%USERPROFILE%\projects`),
		expandEnv(`%USERPROFILE%\dev`),
		expandEnv(`%USERPROFILE%\src`),
		expandEnv(`%USERPROFILE%\work`),
		expandEnv(`%USERPROFILE%\repos`),
		expandEnv(`%USERPROFILE%\git`),
		expandEnv(`%USERPROFILE%\Documents`),
		expandEnv(`%USERPROFILE%\Desktop`),
	}

	seen := make(map[string]bool)
	var roots []string
	for _, c := range candidates {
		c = strings.TrimSuffix(c, `\`)
		if c == "" || seen[c] {
			continue
		}
		if _, err := os.Stat(c); err == nil {
			roots = append(roots, c)
			seen[c] = true
		}
	}
	return roots
}

// ScanNodeModules finds node_modules directories in common developer locations.
// It only flags a directory if a sibling package.json exists (safety check).
func ScanNodeModules() *Category {
	cat := &Category{
		ID:    CatNodeModules,
		Label: "node_modules",
	}

	ctx, cancel := context.WithTimeout(context.Background(), nodeModulesScanTimeout)
	defer cancel()

	recentCutoff := time.Now().Add(-nodeModulesRecentCutoff)
	for _, root := range defaultScanRoots() {
		if ctx.Err() != nil {
			break
		}
		walkForNodeModules(ctx, root, 0, recentCutoff, cat)
	}
	return cat
}

func walkForNodeModules(ctx context.Context, dir string, depth int, recentCutoff time.Time, cat *Category) {
	if depth > nodeModulesMaxDepth || ctx.Err() != nil {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if ctx.Err() != nil {
			return
		}
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "$") || skipDirs[name] {
			continue
		}
		fullPath := filepath.Join(dir, name)
		if name == "node_modules" {
			if _, err := os.Stat(filepath.Join(dir, "package.json")); err != nil {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			warning := ""
			if info.ModTime().After(recentCutoff) {
				warning = "recently used"
			}
			size := dirSize(fullPath)
			cat.Items = append(cat.Items, FileEntry{
				Path:    fullPath,
				Name:    filepath.Base(dir), // project name, not "node_modules"
				Size:    size,
				ModTime: info.ModTime(),
				IsDir:   true,
				Warning: warning,
			})
			cat.TotalSize += size
			continue
		}
		walkForNodeModules(ctx, fullPath, depth+1, recentCutoff, cat)
	}
}
