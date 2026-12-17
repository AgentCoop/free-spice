package hir

import (
	"fmt"

	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/validation"
)

// Visitor receives a structural declaration occurrence and its path. Values
// are borrowed from the program; visitors must not mutate reachable data.
type Visitor func(validation.Path, interface{}) error

// Walk visits declaration containers and declarations
// in deterministic preorder. It does not expand instances, resolve names or
// traverse expression trees; expression.Walk can be used on expression bodies.
// A visitor error stops traversal. Malformed declarations can be inspected;
// only unsafe interface dispatch and excessive containment depth are rejected.
// Missing required payloads are visited as nil; absent optional fields are skipped.
func Walk(p Program, visit Visitor) error {
	if visit == nil {
		return fmt.Errorf("nil HIR visitor")
	}

	if err := visit("", p); err != nil {
		return err
	}
	if err := visit(validation.CircuitPath, p.Circuit); err != nil {
		return err
	}
	for i, n := range p.Circuit.GlobalNets {
		if err := visit(validation.CircuitPath.GlobalNet(i), n); err != nil {
			return err
		}
	}
	if err := walkDesign(p.Circuit.Design, validation.CircuitPath.Design(), visit, 0); err != nil {
		return err
	}
	for i, m := range p.Modules {
		path := validation.ModulePath(i)
		if err := visit(path, m); err != nil {
			return err
		}
		if err := walkScope(m.Scope, path, visit, 0); err != nil {
			return err
		}
	}
	return nil
}
func walkParameters(ps []parameter.Parameter, path validation.Path, visit Visitor, optional bool) error {
	for i, p := range ps {
		if err := visit(path.Parameter(i), p); err != nil {
			return err
		}
		if p.Value != nil || !optional {
			if err := visit(path.Parameter(i).Field("Value"), p.Value); err != nil {
				return err
			}
		}
	}
	return nil
}
func walkScope(s Scope, path validation.Path, visit Visitor, depth int) error {
	if depth > 128 {
		return validation.At(path.Field("Scope"), fmt.Errorf("maximum declaration nesting depth exceeded"))
	}
	if err := visit(path.Field("Scope"), s); err != nil {
		return err
	}
	if err := walkParameters(s.Parameters, path.Field("Scope"), visit, false); err != nil {
		return err
	}
	for i, f := range s.Functions {
		p := path.Function(i)
		if err := visit(p, f); err != nil {
			return err
		}
		if err := visit(p.Field("Body"), f.Body); err != nil {
			return err
		}
		for j, a := range f.Arguments {
			if err := visit(p.Argument(j), a); err != nil {
				return err
			}
		}
	}
	for i, m := range s.Models {
		p := path.Model(i)
		if err := visit(p, m); err != nil {
			return err
		}
		if err := walkParameters(m.Parameters, p, visit, false); err != nil {
			return err
		}
	}
	for i, sub := range s.Subcircuits {
		p := path.Subcircuit(i)
		if err := visit(p, sub); err != nil {
			return err
		}
		for j, port := range sub.Ports {
			if err := visit(p.Port(j), port); err != nil {
				return err
			}
		}
		if err := walkParameters(sub.Parameters, p, visit, true); err != nil {
			return err
		}
		if err := walkDesign(sub.Design, p.Design(), visit, depth+1); err != nil {
			return err
		}
	}
	return nil
}
func walkDesign(d Design, path validation.Path, visit Visitor, depth int) error {
	if err := visit(path, d); err != nil {
		return err
	}
	if err := walkScope(d.Scope, path, visit, depth); err != nil {
		return err
	}
	if err := visit(path.Field("Network"), d.Network); err != nil {
		return err
	}
	for i, dev := range d.Network.Devices {
		if err := device.Walk(dev, path.Device(i), device.Visitor(visit)); err != nil {
			return err
		}
	}
	for i, ins := range d.Network.Instances {
		p := path.Instance(i)
		if err := visit(p, ins); err != nil {
			return err
		}
		if err := visit(p.Field("Target"), ins.Target); err != nil {
			return err
		}
		for j, n := range ins.Terminals {
			if err := visit(p.Terminal(j), n); err != nil {
				return err
			}
		}
		for j, a := range ins.Arguments {
			if err := visit(p.Argument(j), a); err != nil {
				return err
			}
			if err := visit(p.Argument(j).Field("Value"), a.Value); err != nil {
				return err
			}
		}
	}
	for i, c := range d.InitialConditions {
		p := path.Index("InitialConditions", i)
		if err := visit(p, c); err != nil {
			return err
		}
		if err := visit(p.Field("Net"), c.Net); err != nil {
			return err
		}
		if err := visit(p.Field("Value"), c.Value); err != nil {
			return err
		}
	}
	for i, n := range d.NodeSets {
		p := path.Index("NodeSets", i)
		if err := visit(p, n); err != nil {
			return err
		}
		if err := visit(p.Field("Net"), n.Net); err != nil {
			return err
		}
		if err := visit(p.Field("Value"), n.Value); err != nil {
			return err
		}
	}
	return nil
}
