package main

import (
	"os"

	"github.com/fredrir/mistral-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
