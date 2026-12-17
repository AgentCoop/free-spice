package hir

import (
	"fmt"
	"strings"

	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/compiler/hir/waveform"
	"free-spice/pkg/expression"
)

// CheckIntegrity checks representation invariants at an input boundary.
// It does not resolve symbols, enforce declaration uniqueness or validate
// device/model schemas. The structural walker protects against unsafe
// dynamic interface values and excessive containment depth.
func CheckIntegrity(p Program) error { return Walk(p, checkOccurrence) }

// CheckScopeIntegrity checks a standalone collection of reusable declarations,
// for example at a catalog input boundary.
func CheckScopeIntegrity(s Scope) error { return walkScope(s, "", checkOccurrence, 0) }

func checkOccurrence(path validation.Path, node interface{}) error {
	fail := func(field string, message string) error {
		p := path
		if field != "" {
			p = p.Field(field)
		}
		return validation.At(p, fmt.Errorf("%s", message))
	}
	requiredRef := func(name string) error {
		if strings.TrimSpace(name) == "" {
			return fail("Name", "missing reference name")
		}
		return nil
	}
	output := func(o device.SourceOutput) error {
		if o != device.VoltageOutput && o != device.CurrentOutput {
			return fail("Output", "invalid source output")
		}
		return nil
	}
	state := func(s device.SwitchState) error {
		if s > device.SwitchOn {
			return fail("InitialState", "invalid switch state")
		}
		return nil
	}
	switch x := node.(type) {
	case nil:
		return fail("", "missing required value")
	case value.Value:
		return validation.At(path, value.Validate(x))
	case expression.Expression:
		return validation.At(path, expression.Validate(x))
	case reference.Net:
		return requiredRef(x.Name)
	case reference.Device:
		return requiredRef(x.Name)
	case reference.Model:
		return requiredRef(x.Name)
	case reference.Subcircuit:
		return requiredRef(x.Name)
	case reference.Branch:
		if strings.TrimSpace(x.Device.Name) == "" {
			return fail("Device.Name", "missing controlling device")
		}
	case model.Model:
		if strings.TrimSpace(string(x.Type)) == "" {
			return fail("Type", "missing model type")
		}
	case device.Generic:
		if strings.TrimSpace(string(x.Type)) == "" {
			return fail("Type", "missing device kind")
		}
		switch x.Type {
		case device.VoltageSource, device.CurrentSource, device.VCVS, device.VCCS, device.CCVS, device.CCCS, device.BehavioralVoltageSource, device.BehavioralCurrentSource, device.MutualInductance, device.VoltageControlledSwitch, device.CurrentControlledSwitch:
			return fail("Type", "device kind requires a specialized declaration")
		}
	case device.IndependentSource:
		return output(x.Output)
	case device.VoltageControlledSource:
		return output(x.Output)
	case device.CurrentControlledSource:
		return output(x.Output)
	case device.BehavioralSource:
		return output(x.Output)
	case device.InductorCoupling:
		if len(x.Inductors) < 2 {
			return fail("Inductors", "at least two inductor references required")
		}
	case device.VoltageSwitch:
		return state(x.InitialState)
	case device.CurrentSwitch:
		return state(x.InitialState)
	case waveform.PWL:
		if len(x.Points) == 0 {
			return fail("Points", "missing PWL points")
		}
	}
	return nil
}
