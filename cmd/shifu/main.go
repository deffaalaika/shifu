// Command shifu is the CLI and local website behind the shifu Claude Code skill.
package main

import (
	"os"

	"github.com/deffaalaika/shifu/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
