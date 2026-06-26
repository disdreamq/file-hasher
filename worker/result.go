package worker

import (
	"os"
	"sync/atomic"
)

func ProcessResult(res chan Result, filesDone *atomic.Int64, filesTotal int64) {
	resFile, err := os.OpenFile("result.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		os.Exit(2)
		return
	}
	defer resFile.Close()
	for file := range res {
		_, err = resFile.WriteString(file.Path + ":" + string(file.Hash) + "\n")
		done := filesDone.Load()
		if done == filesTotal {
			return
		}
	}
}
