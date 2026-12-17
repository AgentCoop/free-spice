package frontend

import (
	"fmt"
	"io/fs"

	"free-spice/pkg/compiler/frontend/dialect"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
)

// Environment holds reusable source preparation configuration. It is constructed
// through options; source graphs are created separately for each run.
// Supplied loaders must support concurrent use if shared.
type Environment struct {
	loader        source.Loader
	libraries     []resolver.LibrarySource
	resolution    resolver.Options
	dialectPolicy *preprocessor.Policy
}

type Option func(*Environment) error

func NewEnvironment(options ...Option) (*Environment, error) {
	env := &Environment{}
	for _, opt := range options {
		if opt == nil {
			return nil, fmt.Errorf("nil frontend option")
		}
		if err := opt(env); err != nil {
			return nil, err
		}
	}
	if env.resolution.Root.PreprocessorPolicy == nil && env.dialectPolicy != nil {
		policy := *env.dialectPolicy
		env.resolution.Root.PreprocessorPolicy = &policy
	}
	return env, nil
}

func WithSourceLoader(loader source.Loader) Option {
	return func(e *Environment) error {
		if loader == nil {
			return fmt.Errorf("nil source loader")
		}
		e.loader = loader
		return nil
	}
}

func WithFilesystem(fsys fs.FS) Option { return WithSourceLoader(source.NewFSLoader(fsys)) }

func WithResolutionOptions(options resolver.Options) Option {
	return func(e *Environment) error {
		if options.Root.PreprocessorPolicy != nil {
			policy := *options.Root.PreprocessorPolicy
			options.Root.PreprocessorPolicy = &policy
		}
		e.resolution = options
		return nil
	}
}

func WithLibraryFile(path string) Option {
	return func(e *Environment) error {
		if path == "" {
			return fmt.Errorf("empty library path")
		}
		e.libraries = append(e.libraries, resolver.LibrarySource{Path: path})
		return nil
	}
}

func WithLibrarySource(src *source.Source) Option {
	return func(e *Environment) error {
		if src == nil || src.Name() == "" {
			return fmt.Errorf("library requires a named source")
		}
		e.libraries = append(e.libraries, resolver.LibrarySource{Source: src})
		return nil
	}
}

// WithDialect snapshots the currently implemented dialect preprocessing rules.
// An explicit resolution preprocessing policy overrides the dialect default.
func WithDialect(d dialect.Dialect) Option {
	return func(e *Environment) error {
		if d == nil {
			return fmt.Errorf("nil dialect")
		}
		policy := d.Preprocessing()
		e.dialectPolicy = &policy
		return nil
	}
}
