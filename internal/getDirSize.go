package internal

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

// 😒🤔🤔🤔...never used atomic in my life till now...
func GetDirSize(root string) (int64, error) {
	var totalSize atomic.Int64
	var wg sync.WaitGroup

	sem := make(chan struct{}, 32)

	var walk func(dir string)
	walk = func(dir string) {
		defer wg.Done()

		sem <- struct{}{}        // Acquire slot
		entries, err := os.ReadDir(dir)
		<-sem                    // Release slot

		if err != nil {
			// Skip unreadable directories (e.g., permission denied) without crashing
			return
		}

		for _, entry := range entries {
			if entry.IsDir() {
				wg.Add(1)
				go walk(filepath.Join(dir, entry.Name()))
				continue
			}

			// entry.Info() avoids an extra lstat call on Windows and some Unix filesystems
			if info, err := entry.Info(); err == nil {
				totalSize.Add(info.Size())
			}
		}
	}

	wg.Add(1)
	go walk(root)
	wg.Wait()

	return totalSize.Load(), nil
}
