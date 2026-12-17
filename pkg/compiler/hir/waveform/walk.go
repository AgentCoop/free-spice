package waveform

import (
	"fmt"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
)

// Walk visits a waveform and its present numerical fields, including
// each PWL point. Paths are relative to the supplied waveform occurrence.
func Walk(w Waveform, path validation.Path, visit func(validation.Path, interface{}) error) error {
	if visit == nil {
		return fmt.Errorf("nil waveform visitor")
	}
	if err := checkType(w); err != nil {
		return validation.At(path, err)
	}
	if err := visit(path, w); err != nil {
		return err
	}
	fields := func(p validation.Path, fs []field) error {
		for _, f := range fs {
			if f.number != nil || !f.optional {
				if err := visit(p.Field(f.name), f.number); err != nil {
					return err
				}
			}
		}
		return nil
	}
	switch x := w.(type) {
	case Pulse:
		return fields(path, x.fields())
	case Sine:
		return fields(path, x.fields())
	case Exponential:
		return fields(path, x.fields())
	case PWL:
		for i, pt := range x.Points {
			p := path.Index("Points", i)
			if err := visit(p, pt); err != nil {
				return err
			}
			if err := fields(p, pt.fields()); err != nil {
				return err
			}
		}
	}
	return nil
}

// WalkExpressions visits symbolic waveform fields by occurrence.
func WalkExpressions(w Waveform, path validation.Path, visit value.ExpressionVisitor) error {
	if visit == nil {
		return fmt.Errorf("nil expression visitor")
	}
	return Walk(w, path, func(p validation.Path, node interface{}) error {
		if v, ok := node.(value.Value); ok {
			return value.WalkExpressions(v, p, visit)
		}
		return nil
	})
}
