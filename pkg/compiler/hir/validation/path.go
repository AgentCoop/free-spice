package validation

import (
	"fmt"
	"strconv"
	"strings"
)

// Path identifies an occurrence in one normalized declaration snapshot. It is not
// a symbol identity. Cloning preserves paths; insertion/reordering may not.
// The zero value means no subject.
type Path string

const CircuitPath Path = "Circuit"

func ModulePath(index int) Path { return Path(fmt.Sprintf("Modules[%d]", index)) }

func (p Path) Field(name string) Path {
	if p == "" {
		return Path(name)
	}
	return p + "." + Path(name)
}
func (p Path) Index(field string, index int) Path {
	return p.Field(fmt.Sprintf("%s[%d]", field, index))
}

// Design identifies the shared electrical contents of a circuit or subcircuit.
func (p Path) Design() Path { return p.Field("Design") }

func (p Path) ScopeParameter(index int) Path { return p.Field("Scope").Parameter(index) }
func (p Path) Function(index int) Path       { return p.Field("Scope").Index("Functions", index) }
func (p Path) Model(index int) Path          { return p.Field("Scope").Index("Models", index) }
func (p Path) Subcircuit(index int) Path     { return p.Field("Scope").Index("Subcircuits", index) }
func (p Path) Device(index int) Path         { return p.Field("Network").Index("Devices", index) }
func (p Path) Instance(index int) Path       { return p.Field("Network").Index("Instances", index) }
func (p Path) Parameter(index int) Path      { return p.Index("Parameters", index) }
func (p Path) Terminal(index int) Path       { return p.Index("Terminals", index) }
func (p Path) Port(index int) Path           { return p.Index("Ports", index) }
func (p Path) Argument(index int) Path       { return p.Index("Arguments", index) }

func (p Path) GlobalNet(index int) Path { return p.Index("GlobalNets", index) }

// Parent returns the containing occurrence, not an electrical parent.
func (p Path) Parent() Path {
	if i := strings.LastIndexByte(string(p), '.'); i >= 0 {
		return p[:i]
	}
	return ""
}

// ModuleIndex identifies the module root of an occurrence. It is used by
// clients composing independently normalized library modules.
func (p Path) ModuleIndex() (int, bool) {
	s := string(p)
	if !strings.HasPrefix(s, "Modules[") {
		return 0, false
	}
	end := strings.IndexByte(s, ']')
	if end < 8 || (end+1 < len(s) && s[end+1] != '.') {
		return 0, false
	}
	index, err := strconv.Atoi(s[8:end])
	return index, err == nil && index >= 0 && strconv.Itoa(index) == s[8:end]
}

// RebaseModule changes only the module root, retaining the relative path.
func (p Path) RebaseModule(index int) (Path, bool) {
	if _, ok := p.ModuleIndex(); !ok || index < 0 {
		return "", false
	}
	end := strings.IndexByte(string(p), ']')
	return ModulePath(index) + p[end+1:], true
}
