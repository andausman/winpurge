// Package output formats scan and purge results for CLI display.
package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/andausman/winpurge/cleaner"
	"github.com/andausman/winpurge/scanner"
)

const textSep = 60

// PrintScanResult writes a human-readable scan summary table to w.
func PrintScanResult(result *scanner.ScanResult, w io.Writer) {
	sep := strings.Repeat("─", textSep)
	fmt.Fprintln(w, sep)
	fmt.Fprintf(w, "  %-22s  %10s  %s\n", "CATEGORY", "SIZE", "ITEMS")
	fmt.Fprintln(w, sep)
	for _, cat := range result.Categories {
		fmt.Fprintf(w, "  %-22s  %10s  %d items\n",
			cat.Label, scanner.FormatSize(cat.TotalSize), len(cat.Items))
	}
	fmt.Fprintln(w, sep)
	fmt.Fprintf(w, "  %-22s  %10s\n", "TOTAL FOUND", scanner.FormatSize(result.TotalFound))
	fmt.Fprintln(w, sep)
	fmt.Fprintf(w, "  Scanned in %v\n", result.Duration)
}

// PrintPurgeResult writes a human-readable purge summary to w.
func PrintPurgeResult(result *cleaner.PurgeResult, w io.Writer) {
	fmt.Fprintln(w, "Purge complete.")
	fmt.Fprintf(w, "  Freed:          %s in %v\n",
		scanner.FormatSize(result.TotalFreed), result.Duration)
	fmt.Fprintf(w, "  Items deleted:  %d\n", result.DeletedCount)
	if result.SkippedCount > 0 {
		fmt.Fprintf(w, "  Errors skipped: %d (see %s)\n", result.SkippedCount, result.LogPath)
	}
}
