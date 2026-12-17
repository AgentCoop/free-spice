package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"help", []string{"--help"}, 0, "Usage:"},
		{"version", []string{"--version"}, 0, "free-spice 0.0.1-dev"},
		{"unsupported", []string{"run", "circuit.cir"}, 2, "unsupported command"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if got := Run(tc.args, &out, &errOut); got != tc.code {
				t.Fatalf("exit status = %d, want %d", got, tc.code)
			}
			if !strings.Contains(out.String()+errOut.String(), tc.want) {
				t.Fatalf("unexpected output: %q / %q", out.String(), errOut.String())
			}
		})
	}
}
