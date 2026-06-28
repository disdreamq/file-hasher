package scanner

import (
	"context"
	"io/fs"
	"path/filepath"
	"sync/atomic"
)

func Scan(ctx context.Context, path string, filesTotal *atomic.Int64, files chan string) {
	defer close(files)
	filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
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
}
