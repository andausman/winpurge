package scanner

import (
	"sync"
	"time"
)

// Scan runs all category scanners concurrently and returns a combined result.
// isAdmin controls whether paths requiring elevation are included.
func Scan(isAdmin bool) (*ScanResult, error) {
	start := time.Now()

	scanners := []func() *Category{
		func() *Category { return ScanWindows(isAdmin) },
		ScanNodeModules,
		ScanBrowser,
		ScanDownloads,
		ScanRecycle,
	}

	results := make([]*Category, len(scanners))
	var wg sync.WaitGroup
	for i, fn := range scanners {
		wg.Add(1)
		go func(idx int, f func() *Category) {
			defer wg.Done()
			results[idx] = f()
		}(i, fn)
	}
	wg.Wait()

	sr := &ScanResult{
		Categories: results,
		ScannedAt:  start,
		Duration:   time.Since(start),
		IsAdmin:    isAdmin,
	}
	for _, cat := range sr.Categories {
		sr.TotalFound += cat.TotalSize
	}
	return sr, nil
}
