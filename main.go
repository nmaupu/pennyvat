package main

import (
	"os"

	"github.com/nmaupu/pennyvat/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
