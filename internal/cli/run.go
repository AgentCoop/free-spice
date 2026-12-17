package cli

import (
	"fmt"
	"io"
)

const version = "0.0.1-dev"

const usage = `free-spice — PSpice-compatible simulator (development scaffold)

Usage:
  free-spice --help
  free-spice --version
  free-spice parse [--title] [--require-end] <file>

Circuit simulation is not implemented yet.
`

// Run executes the CLI and returns the process exit status.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--help" || args[0] == "-h" || args[0] == "help")) {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if len(args) == 1 && (args[0] == "--version" || args[0] == "version") {
		fmt.Fprintln(stdout, "free-spice", version)
		return 0
	}
	if args[0] == "parse" {
		return runParse(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "free-spice: unsupported command or arguments: %q\n", args)
	fmt.Fprint(stderr, usage)
	return 2
}
