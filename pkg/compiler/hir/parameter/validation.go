package parameter

import (
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
)

// ValidateAll checks required parameter payloads at an input boundary.
// Names, duplicates and schema compatibility are semantic concerns.
func ValidateAll(ps []Parameter) error {
	for i, p := range ps {
		if err := value.Validate(p.Value); err != nil {
			return validation.At(validation.Path("").Parameter(i).Field("Value"), err)
		}
	}
	return nil
}

// Clone copies the slice while sharing immutable values.
func Clone(ps []Parameter) []Parameter { return append([]Parameter(nil), ps...) }
