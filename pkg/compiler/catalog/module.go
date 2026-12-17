package catalog

import (
	"context"
	"fmt"

	"free-spice/pkg/compiler/hir"
)

// ResolveModule acquires explicitly requested external definitions, in query
// order, before core compilation. Providers are searched in supplied order.
// It does not discover transitive symbol dependencies or bind circuit names.
func ResolveModule(ctx context.Context, name string, queries []Query, providers ...Provider) (hir.Module, error) {
	m := hir.Module{Name: name}

	if err := ctx.Err(); err != nil {
		return hir.Module{}, err
	}
	seen := make(map[Query]bool)
	for _, q := range queries {
		key := normalize(q)
		if seen[key] {
			return hir.Module{}, fmt.Errorf("duplicate external query %v", q)
		}
		seen[key] = true
		d, err := Resolve(ctx, q, providers...)
		if err != nil {
			return hir.Module{}, err
		}
		if d.Model != nil {
			m.Scope.Models = append(m.Scope.Models, *d.Model)
		} else {
			m.Scope.Subcircuits = append(m.Scope.Subcircuits, *d.Subcircuit)
		}
	}
	return m, nil
}
