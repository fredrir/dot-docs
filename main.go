package main

import (
	"os"

	"github.com/fredrir/dot-docs/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
