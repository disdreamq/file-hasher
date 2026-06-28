package worker

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
)

func ProcessResult(ctx context.Context, res chan Result, filesDone *atomic.Int64, filesTotal *atomic.Int64, wg *sync.WaitGroup) {
	wg.Done()
	resFile, err := os.OpenFile("result.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		panic(err)
	}
	defer resFile.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case file, ok := <-res:
			if !ok {
				return
			}
			_, err = resFile.WriteString(file.Path + ":" + string(file.Hash) + "\n")
		}
	}
}
