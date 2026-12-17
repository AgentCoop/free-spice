package device

import (
	"fmt"

	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/compiler/hir/waveform"
	"free-spice/pkg/expression"
)

// Visitor receives borrowed device occurrences; it must not mutate them.
type Visitor func(validation.Path, interface{}) error

// Walk visits a declaration and its children at the supplied occurrence.
// Required missing payloads are passed as nil; optional absent fields are skipped.
// Only unsupported concrete device types prevent traversal.
func Walk(d Device, path validation.Path, visit Visitor) error {
	if visit == nil {
		return fmt.Errorf("nil device visitor")
	}
	if err := checkType(d); err != nil {
		return validation.At(path, err)
	}
	if err := visit(path, d); err != nil {
		return err
	}
	if err := walkParameters(d.DeviceParameters(), path, visit); err != nil {
		return err
	}
	if connected, ok := d.(ConnectedDevice); ok {
		for _, c := range connected.Connections() {
			if err := visit(path.Field(string(c.Path)), c.Net); err != nil {
				return err
			}
		}
	}
	model := func(m *reference.Model) error {
		if m == nil {
			return nil
		}
		return visit(path.Field("Model"), *m)
	}

	switch x := d.(type) {
	case Generic:
		return model(x.Model)
	case IndependentSource:
		if x.DC != nil {
			if err := visit(path.Field("DC"), x.DC); err != nil {
				return err
			}
		}
		if x.AC != nil {
			p := path.Field("AC")
			if err := visit(p, *x.AC); err != nil {
				return err
			}
			if err := visit(p.Field("Magnitude"), x.AC.Magnitude); err != nil {
				return err
			}
			if x.AC.Phase != nil {
				if err := visit(p.Field("Phase"), x.AC.Phase); err != nil {
					return err
				}
			}
		}
		if x.Waveform != nil {
			return waveform.Walk(x.Waveform, path.Field("Waveform"), visit)
		}
	case VoltageControlledSource:
		return visit(path.Field("Gain"), x.Gain)
	case CurrentControlledSource:
		if err := visit(path.Field("Control"), x.Control); err != nil {
			return err
		}
		return visit(path.Field("Gain"), x.Gain)
	case BehavioralSource:
		return visit(path.Field("Expression"), x.Expression)
	case InductorCoupling:
		for i, ind := range x.Inductors {
			if err := visit(path.Index("Inductors", i), ind); err != nil {
				return err
			}
		}
		if err := visit(path.Field("Coefficient"), x.Coefficient); err != nil {
			return err
		}
		return model(x.Model)
	case VoltageSwitch:
		return model(x.Model)
	case CurrentSwitch:
		if err := visit(path.Field("Control"), x.Control); err != nil {
			return err
		}
		return model(x.Model)
	}
	return nil
}

func walkParameters(ps []parameter.Parameter, path validation.Path, visit Visitor) error {
	for i, p := range ps {
		if err := visit(path.Parameter(i), p); err != nil {
			return err
		}
		if err := visit(path.Parameter(i).Field("Value"), p.Value); err != nil {
			return err
		}
	}
	return nil
}

// WalkExpressions visits every expression root within one device declaration.
func WalkExpressions(d Device, path validation.Path, visit value.ExpressionVisitor) error {
	if visit == nil {
		return fmt.Errorf("nil expression visitor")
	}
	return Walk(d, path, func(p validation.Path, node interface{}) error {
		switch x := node.(type) {
		case expression.Expression:
			return visit(p, x)
		case value.Value:
			return value.WalkExpressions(x, p, visit)
		}
		return nil
	})
}
