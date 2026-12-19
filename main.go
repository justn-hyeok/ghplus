package main

import (
	"fmt"
	"os"

	"ghplus/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, cli.ErrorText(os.Args[1:], err))
		os.Exit(1)
	}
}
