package main

import (
	"fmt"

	"github.com/nmaupu/pennyvat/cfg"
)

func main() {
	cfg, err := cfg.Load("./config.yaml")
	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v\n", *cfg)
}
