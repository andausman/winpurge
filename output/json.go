package output

import (
	"encoding/json"

	"github.com/andausman/winpurge/cleaner"
	"github.com/andausman/winpurge/scanner"
)

// JSONScanResult serialises a ScanResult to indented JSON.
func JSONScanResult(result *scanner.ScanResult) ([]byte, error) {
	type categoryJSON struct {
		ID        string `json:"id"`
		Label     string `json:"label"`
		TotalSize int64  `json:"total_size"`
		Items     int    `json:"items"`
	}
	type payload struct {
		Categories []categoryJSON `json:"categories"`
		TotalFound int64          `json:"total_found"`
		ScannedAt  string         `json:"scanned_at"`
		Duration   string         `json:"duration"`
	}

	p := payload{
		TotalFound: result.TotalFound,
		ScannedAt:  result.ScannedAt.Format("2006-01-02T15:04:05Z07:00"),
		Duration:   result.Duration.String(),
	}
	for _, cat := range result.Categories {
		p.Categories = append(p.Categories, categoryJSON{
			ID:        string(cat.ID),
			Label:     cat.Label,
			TotalSize: cat.TotalSize,
			Items:     len(cat.Items),
		})
	}
	return json.MarshalIndent(p, "", "  ")
}

// JSONPurgeResult serialises a PurgeResult to indented JSON.
func JSONPurgeResult(result *cleaner.PurgeResult) ([]byte, error) {
	return json.MarshalIndent(map[string]any{
		"total_freed":   result.TotalFreed,
		"deleted_count": result.DeletedCount,
		"skipped_count": result.SkippedCount,
		"duration":      result.Duration.String(),
		"log_path":      result.LogPath,
	}, "", "  ")
}
