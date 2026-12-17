package hir

// Module collects reusable declarations. Module names describe import
// boundaries, not source paths or implicit qualified namespaces. Scope and
// duplicate symbol policy belong to semantic compilation.
type Module struct {
	// Name is an optional label for diagnostics and import attribution.
	Name  string
	Scope Scope
}

func (m Module) Clone() Module { m.Scope = m.Scope.Clone(); return m }
