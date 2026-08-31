package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"

	"github.com/meteoradev/file-hasher/worker"
)

func main() {
	path := flag.String("path", ".", "path to the directory")
	workers := flag.Int("workers", 10, "number of workers")

	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	worker.Run(*path, *workers, ctx)

}

