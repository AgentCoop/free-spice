package validation

import (
	"fmt"
	"strings"
)

// Name checks an unresolved declaration or reference name.
func Name(v, kind string) error {
	if strings.TrimSpace(v) == "" || strings.TrimSpace(v) != v {
		return fmt.Errorf("invalid %s name %q", kind, v)
	}
	return nil
}
