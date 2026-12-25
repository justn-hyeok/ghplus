package main

import (
	"errors"
	"fmt"
	"os"

	"ghplus/internal/ci"
	"ghplus/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, cli.ErrorText(os.Args[1:], err))
		if errors.Is(err, ci.ErrTimeout) {
			os.Exit(124) // Same status as timeout(1).
		}
		os.Exit(1)
	}
}
