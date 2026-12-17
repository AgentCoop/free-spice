package analysis

import (
	"fmt"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
)

// DCSweepTarget identifies a source, parameter or temperature to vary.
type DCSweepTarget struct {
	Source      *reference.Device
	Parameter   *reference.Parameter
	Temperature bool
}

func (t DCSweepTarget) Validate() error {
	n := 0
	if t.Source != nil {
		n++
		if err := validation.At("Name", validation.Name(t.Source.Name, "reference")); err != nil {
			return at("Source", err)
		}
	}
	if t.Parameter != nil {
		n++
		if err := validation.At("Name", validation.Name(t.Parameter.Name, "reference")); err != nil {
			return at("Parameter", err)
		}
	}
	if t.Temperature {
		n++
	}
	if n != 1 {
		return fmt.Errorf("exactly one DC sweep target required")
	}
	return nil
}

// DCSweep describes a linear sweep. Step sign and range are evaluated later.
type DCSweep struct {
	Target            DCSweepTarget
	Start, Stop, Step value.Numeric
}

func (s DCSweep) Validate() error {
	if err := s.Target.Validate(); err != nil {
		return at("Target", err)
	}
	for _, f := range []struct {
		name string
		v    value.Numeric
	}{{"Start", s.Start}, {"Stop", s.Stop}, {"Step", s.Step}} {
		if err := value.ValidateNumeric(f.v); err != nil {
			return at(f.name, err)
		}
	}
	return nil
}

// DC requests nested static sweeps, innermost first.
type DC struct{ Sweeps []DCSweep }

func (DC) Kind() Kind { return DCKind }
func (DC) analysis()  {}
func (a DC) Validate() error {
	if len(a.Sweeps) == 0 {
		return at("Sweeps", fmt.Errorf("missing DC sweeps"))
	}
	for i, s := range a.Sweeps {
		if err := s.Validate(); err != nil {
			return validation.At(validation.Path("").Index("Sweeps", i), err)
		}
	}
	return nil
}
func (a DC) Clone() Analysis {
	a.Sweeps = append([]DCSweep(nil), a.Sweeps...)
	for i := range a.Sweeps {
		if a.Sweeps[i].Target.Parameter != nil {
			p := *a.Sweeps[i].Target.Parameter
			a.Sweeps[i].Target.Parameter = &p
		}
		if a.Sweeps[i].Target.Source != nil {
			d := *a.Sweeps[i].Target.Source
			a.Sweeps[i].Target.Source = &d
		}
	}
	return a
}
