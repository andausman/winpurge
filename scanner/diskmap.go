package scanner

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	diskLevelTimeout  = 20 * time.Second
	diskLevelMaxDepth = 3
)

// DiskNode is one entry in the Disk Explorer view.
type DiskNode struct {
	Path     string
	Name     string
	Size     int64
	IsDir    bool
	IsJunk   bool
	JunkNote string
}

// ScanDiskLevel reads one directory level and sizes each child.
// Directory sizes are estimated with a shallow walk (diskLevelMaxDepth levels deep)
// to keep the call fast enough for interactive use.
func ScanDiskLevel(root string) ([]*DiskNode, error) {
	ctx, cancel := context.WithTimeout(context.Background(), diskLevelTimeout)
	defer cancel()

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	nodes := make([]*DiskNode, 0, len(entries))
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		name := e.Name()
		if strings.HasPrefix(name, "$") {
			continue
		}
		fullPath := filepath.Join(root, name)
		info, err := e.Info()
		if err != nil {
			continue
		}
		size := info.Size()
		if e.IsDir() {
			size = shallowSize(ctx, fullPath, 0)
		}
		isJunk, note := classifyJunk(name, fullPath)
		nodes = append(nodes, &DiskNode{
			Path:     fullPath,
			Name:     name,
			Size:     size,
			IsDir:    e.IsDir(),
			IsJunk:   isJunk,
			JunkNote: note,
		})
	}

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Size > nodes[j].Size
	})
	return nodes, nil
}

// shallowSize sums file sizes within path up to diskLevelMaxDepth levels deep.
// It is intentionally lossy: very deep trees are under-counted for speed.
func shallowSize(ctx context.Context, path string, depth int) int64 {
	if depth > diskLevelMaxDepth || ctx.Err() != nil {
		return 0
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	var size int64
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		child := filepath.Join(path, e.Name())
		if e.IsDir() {
			size += shallowSize(ctx, child, depth+1)
		} else if info, err := e.Info(); err == nil {
			size += info.Size()
		}
	}
	return size
}

// classifyJunk reports whether a directory name matches a known junk pattern
// and returns a short label for display.
func classifyJunk(name, path string) (bool, string) {
	switch strings.ToLower(name) {
	case "node_modules":
		return true, "node_modules"
	case ".next":
		return true, "Next.js cache"
	case "dist", "build", "out":
		return true, "build artifacts"
	case "target":
		return true, "Rust build"
	case "__pycache__":
		return true, "Python cache"
	case ".cache", ".parcel-cache", ".turbo":
		return true, "dev cache"
	case ".venv", "venv", "env":
		return true, "Python env"
	case "temp", "tmp":
		return true, "temp files"
	}
	lpath := strings.ToLower(path)
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lpath, `google\chrome\user data`) && lower == "cache":
		return true, "Chrome cache"
	case strings.Contains(lpath, `microsoft\edge\user data`) && lower == "cache":
		return true, "Edge cache"
	case strings.Contains(lpath, `mozilla\firefox\profiles`) && lower == "cache2":
		return true, "Firefox cache"
	}
	return false, ""
}
