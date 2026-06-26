package worker

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
)

type Hash string

func ProcessFile(filesDone *atomic.Int64, files chan string, res chan Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for file := range files {
		filesDone.Add(1)
		res <- Result{Path: file, Hash: calculateHash(file)}
	}
}

func calculateHash(path string) Hash {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	h := sha256.New()
	buf := make([]byte, 32*1024)
	if _, err := io.CopyBuffer(h, f, buf); err != nil {
		return ""
	}

	return Hash(fmt.Sprintf("%x", h.Sum(nil)))
}
