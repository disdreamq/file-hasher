package progress

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func ProgressLine(ctx context.Context, filesTotal *int64, filesDone *atomic.Int64, wgScan *sync.WaitGroup, files chan string) {
	const (
		reset  = "\033[0m"
		red    = "\033[31m"
		green  = "\033[32m"
		yellow = "\033[33m"
	)

	progress := map[int64]string{
		0:  red + "[" + strings.Repeat("-", 20) + "]",
		1:  red + "[" + strings.Repeat("0", 2) + strings.Repeat("-", 18) + "]",
		2:  red + "[" + strings.Repeat("0", 4) + strings.Repeat("-", 16) + "]",
		3:  red + "[" + strings.Repeat("0", 6) + strings.Repeat("-", 14) + "]",
		4:  yellow + "[" + strings.Repeat("0", 8) + strings.Repeat("-", 12) + "]",
		5:  yellow + "[" + strings.Repeat("0", 10) + strings.Repeat("-", 10) + "]",
		6:  yellow + "[" + strings.Repeat("0", 12) + strings.Repeat("-", 8) + "]",
		7:  yellow + "[" + strings.Repeat("0", 14) + strings.Repeat("-", 6) + "]",
		8:  green + "[" + strings.Repeat("0", 16) + strings.Repeat("-", 4) + "]",
		9:  green + "[" + strings.Repeat("0", 18) + strings.Repeat("-", 2) + "]",
		10: green + "[" + strings.Repeat("0", 20) + strings.Repeat("-", 0) + "]",
	}

	fmt.Printf("\r" + progress[0] + reset)
	wgScan.Wait()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		select {
		case <-ctx.Done():
			fmt.Printf("\n" + "Cancelled" + "\n")
			close(files)
			return
		default:
		}
		done := filesDone.Load()
		if *filesTotal == 0 {
			continue
		}
		fmt.Printf("\r" + progress[int64(float64(done)/(float64(*filesTotal))*10)] + reset)
		if done == *filesTotal {
			close(files)
			return
		}
	}
}
