package main

import (
	"os"

	"github.com/jay240322/Dexo/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
