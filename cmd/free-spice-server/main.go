// Command free-spice-server reserves the entry point for remote simulation.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "free-spice-server: remote simulation is not implemented yet")
	os.Exit(1)
}
