package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FormatSize returns a human-readable size string (e.g. "4.7 GB", "320.1 MB").
func FormatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// expandEnv expands Windows-style %VAR% environment variables.
// Go's os.ExpandEnv only handles $VAR syntax, so we use this for all Windows paths.
func expandEnv(s string) string {
	var result strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '%' {
			j := strings.Index(s[i+1:], "%")
			if j >= 0 {
				result.WriteString(os.Getenv(s[i+1 : i+1+j]))
				i += 2 + j
				continue
			}
		}
		result.WriteByte(s[i])
		i++
	}
	return result.String()
}

// dirSize returns the total size of all files under path, skipping errors.
func dirSize(path string) int64 {
	var size int64
	_ = filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

// availableDrives returns the root paths of all accessible drives (e.g. "C:\").
func availableDrives() []string {
	var drives []string
	for _, letter := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		drive := string(letter) + `:\`
		if _, err := os.Stat(drive); err == nil {
			drives = append(drives, drive)
		}
	}
	return drives
}
