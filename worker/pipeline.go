package worker

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/disdreamq/file-hasher/progress"
	"github.com/disdreamq/file-hasher/scanner"
)

type Result struct {
	Path string
	Hash Hash
}

func Run(basePath string, workers int, ctx context.Context) {
	var filesTotal atomic.Int64
	var filesDone atomic.Int64

	files := make(chan string, 5000)
	res := make(chan Result, 2048)

	wg := sync.WaitGroup{}
	wgScan := sync.WaitGroup{}
	wgResult := sync.WaitGroup{}

	wgResult.Add(1)
	wgScan.Add(1)

	go scanner.Scan(ctx, basePath, &filesTotal, files, &wgScan)
	go ProcessResult(ctx, res, &filesDone, &filesTotal)
	go progress.ProgressLine(ctx, &filesTotal, &filesDone, &wgScan, files)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go ProcessFile(ctx, &filesDone, files, res, &wg)
	}
	// files <- basePath
	wg.Wait()
	close(res)
}
