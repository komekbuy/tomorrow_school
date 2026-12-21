package main

import (
	"go-refresh-mini/internal/pipeline"
	"os"
)

func main() {
	pipeline.Run(os.Args)
}
