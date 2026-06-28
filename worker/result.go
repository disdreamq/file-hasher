package worker

import (
	"context"
	"os"
	"sync/atomic"
)

func ProcessResult(ctx context.Context, res chan Result, filesDone *atomic.Int64, filesTotal *atomic.Int64) {
	resFile, err := os.OpenFile("result.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		os.Exit(2)
		return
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
