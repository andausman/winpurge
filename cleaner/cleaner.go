// Package cleaner deletes selected items and writes an audit log.
package cleaner

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/andausman/winpurge/scanner"
)

// PurgeResult summarises the outcome of a Purge call.
type PurgeResult struct {
	TotalFreed   int64
	DeletedCount int
	SkippedCount int
	Duration     time.Duration
	// LogPath is the absolute path of the audit log file.
	LogPath string
	// Errors contains one entry per skipped file, for display in the TUI.
	Errors []string
}

// Purge deletes each item in items, logging every action to %APPDATA%\winpurge\purge.log.
// Locked or inaccessible files are skipped and counted in PurgeResult.SkippedCount;
// they never cause Purge to return an error.
func Purge(items []scanner.FileEntry) (*PurgeResult, error) {
	logDir := os.ExpandEnv(`%APPDATA%\winpurge`)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}

	logPath := filepath.Join(logDir, "purge.log")
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open purge log: %w", err)
	}
	defer f.Close()

	logger := log.New(f, "", log.LstdFlags)
	logger.Printf("=== purge started: %d item(s) ===", len(items))

	result := &PurgeResult{LogPath: logPath}
	start := time.Now()

	for _, item := range items {
		var delErr error
		if item.IsDir {
			delErr = os.RemoveAll(item.Path)
		} else {
			delErr = os.Remove(item.Path)
		}

		if delErr != nil {
			msg := fmt.Sprintf("SKIP %s: %v", item.Path, delErr)
			logger.Println(msg)
			result.Errors = append(result.Errors, msg)
			result.SkippedCount++
		} else {
			logger.Printf("DEL  %s (%s)", item.Path, scanner.FormatSize(item.Size))
			result.TotalFreed += item.Size
			result.DeletedCount++
		}
	}

	result.Duration = time.Since(start)
	logger.Printf("=== purge done: freed %s, %d deleted, %d skipped ===",
		scanner.FormatSize(result.TotalFreed), result.DeletedCount, result.SkippedCount)

	return result, nil
}
