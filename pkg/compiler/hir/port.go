package hir

// Port declares a formal subcircuit terminal.
type Port struct {
	Name string
}

// Ports constructs an ordered formal port list.
func Ports(names ...string) []Port {
	out := make([]Port, len(names))
	for i, n := range names {
		out[i] = Port{Name: n}
	}
	return out
}
