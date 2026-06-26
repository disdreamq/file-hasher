package scanner

import (
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

func Scan(path string, fileCounter *int64, files chan string, wgScan *sync.WaitGroup) {
	defer wgScan.Done()
	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			files <- path
			*fileCounter++
		}
		return nil
	})

	if err != nil {
		os.Exit(1)
	}
}
