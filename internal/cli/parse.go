package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"free-spice/pkg/compiler/frontend/netlist"
)

func runParse(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("parse", flag.ContinueOnError)
	flags.SetOutput(stderr)
	title := flags.Bool("title", false, "treat the first physical line as the deck title")
	requireEnd := flags.Bool("require-end", false, "require a root .END directive")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: free-spice parse [--title] [--require-end] <file>")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	r, err := netlist.ParseFile(context.Background(), flags.Arg(0), netlist.Options{FirstLineIsTitle: *title, RequireEnd: *requireEnd})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	for _, d := range r.Diagnostics {
		fmt.Fprintln(stderr, d.String())
	}
	if r.Diagnostics.HasErrors() {
		return 1
	}
	return 0
}
