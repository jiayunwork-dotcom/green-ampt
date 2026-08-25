package main

import (
	"os"

	"green-ampt/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
