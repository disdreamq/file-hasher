package main

import (
	"flag"

	"github.com/disdreamq/file-hasher/worker"
)

func main() {
	path := flag.String("path", ".", "path to the directory")
	workers := flag.Int("workers", 10, "number of workers")
	flag.Parse()
	worker.Run(*path, *workers)

}
