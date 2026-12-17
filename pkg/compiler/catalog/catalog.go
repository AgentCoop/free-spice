// Package catalog provides externally supplied model definitions and lookup
// contracts. Source declaration visibility is handled by semantic analysis.
package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/model"
)

type Kind string

const (
	ModelKind      Kind = "model"
	SubcircuitKind Kind = "subcircuit"
)

// ErrNotFound is the only error that permits fallback to another provider.
var ErrNotFound = errors.New("definition not found")

type Query struct {
	Kind Kind
	Name string
}

// ModelDefinition is a compatibility name for a normalized model.
type ModelDefinition = model.Model

// Definition is a discriminated union of source-independent declarations.
type Definition struct {
	Model      *model.Model
	Subcircuit *hir.Subcircuit
}

func (d Definition) Query() (Query, error) {
	if (d.Model == nil) == (d.Subcircuit == nil) {
		return Query{}, fmt.Errorf("exactly one definition payload is required")
	}
	if d.Model != nil {
		if strings.TrimSpace(d.Model.Name) == "" {
			return Query{}, fmt.Errorf("missing model name")
		}
		return Query{Kind: ModelKind, Name: d.Model.Name}, nil
	}
	if strings.TrimSpace(d.Subcircuit.Name) == "" {
		return Query{}, fmt.Errorf("missing subcircuit name")
	}
	return Query{Kind: SubcircuitKind, Name: d.Subcircuit.Name}, nil
}

func checkDefinition(d Definition) error {
	if d.Model != nil {
		// Preserve catalog's case-insensitive model parameter policy.
		keys := make(map[string]bool, len(d.Model.Parameters))
		for _, p := range d.Model.Parameters {
			n := strings.ToUpper(p.Name)
			if keys[n] {
				return fmt.Errorf("duplicate model parameter %q", p.Name)
			}
			keys[n] = true
		}
		return hir.CheckScopeIntegrity(hir.Scope{Models: []model.Model{*d.Model}})
	}
	return hir.CheckScopeIntegrity(hir.Scope{Subcircuits: []hir.Subcircuit{*d.Subcircuit}})
}

func normalize(q Query) Query { q.Name = strings.ToUpper(q.Name); return q }

// clone protects catalog-owned data from caller mutation.
func clone(d Definition) Definition {
	if d.Model != nil {
		m := d.Model.Clone()
		return Definition{Model: &m}
	}
	sub := d.Subcircuit.Clone()
	return Definition{Subcircuit: &sub}
}

// Provider resolves an external definition. Implementations shared by
// concurrent compilations must support concurrent lookup.
type Provider interface {
	Resolve(context.Context, Query) (Definition, error)
}

type ProviderFunc func(context.Context, Query) (Definition, error)

func (f ProviderFunc) Resolve(ctx context.Context, q Query) (Definition, error) { return f(ctx, q) }

// Registry stores programmatic definitions in separate model and subcircuit
// namespaces. Duplicate names are rejected case-insensitively.
type Registry struct {
	mu          sync.RWMutex
	definitions map[Query]Definition
}

func NewRegistry() *Registry { return &Registry{definitions: make(map[Query]Definition)} }

func (r *Registry) Register(d Definition) error {
	q, err := d.Query()
	if err != nil {
		return err
	}
	if err := checkDefinition(d); err != nil {
		return err
	}
	d = clone(d)
	q = normalize(q)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.definitions == nil {
		r.definitions = make(map[Query]Definition)
	}
	if _, ok := r.definitions[q]; ok {
		return fmt.Errorf("duplicate %s %q", q.Kind, q.Name)
	}
	r.definitions[q] = d
	return nil
}

func (r *Registry) Resolve(ctx context.Context, q Query) (Definition, error) {
	if err := ctx.Err(); err != nil {
		return Definition{}, err
	}
	r.mu.RLock()
	d, ok := r.definitions[normalize(q)]
	r.mu.RUnlock()
	if !ok {
		return Definition{}, fmt.Errorf("%w: %s %q", ErrNotFound, q.Kind, q.Name)
	}
	return clone(d), nil
}

// Resolve searches ordered providers. Any error other than ErrNotFound is
// propagated. Provider results must match the requested kind and name.
func Resolve(ctx context.Context, q Query, providers ...Provider) (Definition, error) {
	if err := ctx.Err(); err != nil {
		return Definition{}, err
	}
	if (q.Kind != ModelKind && q.Kind != SubcircuitKind) || strings.TrimSpace(q.Name) == "" {
		return Definition{}, fmt.Errorf("invalid definition query")
	}
	for _, p := range providers {
		if err := ctx.Err(); err != nil {
			return Definition{}, err
		}
		if p == nil {
			return Definition{}, fmt.Errorf("nil catalog provider")
		}
		d, err := p.Resolve(ctx, q)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return Definition{}, err
		}
		actual, err := d.Query()
		if err != nil {
			return Definition{}, err
		}
		if normalize(actual) != normalize(q) {
			return Definition{}, fmt.Errorf("provider returned %v for query %v", actual, q)
		}
		if err := checkDefinition(d); err != nil {
			return Definition{}, err
		}
		return clone(d), nil
	}
	return Definition{}, fmt.Errorf("%w: %s %q", ErrNotFound, q.Kind, q.Name)
}
