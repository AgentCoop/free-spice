package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseCommand(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		code         int
	}{
		{"valid", "R1 IN 0 1k\n.END\n", 0},
		{"invalid", "R1 IN\n.END\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.cir")
			if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			if code := Run([]string{"parse", "--require-end", path}, &out, &stderr); code != tc.code {
				t.Fatalf("code=%d; stderr=%s", code, stderr.String())
			}
			if !strings.Contains(out.String(), "\"document\"") {
				t.Fatal(out.String())
			}
			if tc.code != 0 && !strings.Contains(stderr.String(), "invalid-element") {
				t.Fatal(stderr.String())
			}
		})
	}
}
