package analysis

import (
	"fmt"
	"free-spice/pkg/compiler/hir/validation"
)

func at(field string, err error) error { return validation.At(validation.Path(field), err) }

// Validate checks the concrete type before dispatch to reject nil interfaces,
// typed nil pointers, pointers to values and unsupported implementations.
func Validate(a Analysis) error {
	switch v := a.(type) {
	case OperatingPoint:
		return v.Validate()
	case AC:
		return v.Validate()
	case Transient:
		return v.Validate()
	case DC:
		return v.Validate()
	case Noise:
		return v.Validate()
	default:
		return fmt.Errorf("invalid analysis declaration %T; use analysis values", a)
	}
}

// Clone copies a valid declaration. Validate untrusted input before cloning.
func Clone(a Analysis) Analysis {
	switch v := a.(type) {
	case OperatingPoint:
		return v.Clone()
	case AC:
		return v.Clone()
	case Transient:
		return v.Clone()
	case DC:
		return v.Clone()
	case Noise:
		return v.Clone()
	default:
		panic("invalid analysis declaration; validate before cloning")
	}
}
