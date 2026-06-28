package scanner

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

func Scan(ctx context.Context, path string, filesTotal *atomic.Int64, files chan string, wgScan *sync.WaitGroup) {
	defer wgScan.Done()
	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			select {
			case files <- path:
				filesTotal.Add(1)
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return nil
	})

	if err != nil {
		os.Exit(1)
	}
}
