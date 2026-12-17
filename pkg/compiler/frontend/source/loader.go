package source

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Request identifies a path relative to its containing source. An empty
// Parent denotes a root request. Loader implementations define origin syntax.
type Request struct {
	Parent *Source
	Path   string
}

// Loader retrieves immutable source snapshots. Implementations must return
// a stable canonical origin for aliases of the same file within a session.
type Loader interface {
	Load(context.Context, Request) (*Source, error)
}

type LoaderFunc func(context.Context, Request) (*Source, error)

func (f LoaderFunc) Load(ctx context.Context, r Request) (*Source, error) { return f(ctx, r) }

// FSLoader reads paths relative to an io/fs root. It supports embed.FS,
// os.DirFS and custom filesystems. It rejects absolute and escaping paths.
// os.DirFS itself does not prevent symlink escapes; use a confined FS for
// untrusted input.
type FSLoader struct{ fsys fs.FS }

func NewFSLoader(fsys fs.FS) *FSLoader { return &FSLoader{fsys: fsys} }

func resolvePath(r Request) (string, error) {
	if r.Path == "" || strings.ContainsAny(r.Path, "\\:\x00") || path.IsAbs(r.Path) {
		return "", fmt.Errorf("invalid relative source path %q", r.Path)
	}
	name := r.Path
	if r.Parent != nil {
		name = path.Join(path.Dir(r.Parent.Name()), name)
	} else {
		name = path.Clean(name)
	}
	if name == "." || !fs.ValidPath(name) {
		return "", fmt.Errorf("source path escapes root or is invalid: %q", r.Path)
	}
	return name, nil
}

func (l *FSLoader) Load(ctx context.Context, r Request) (*Source, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name, err := resolvePath(r)
	if err != nil {
		return nil, err
	}
	if l.fsys == nil {
		return nil, fmt.Errorf("nil source filesystem")
	}
	b, err := fs.ReadFile(l.fsys, name)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return New(name, string(b)), nil
}

// MemoryLoader is a read-only collection of virtual files. Paths follow the
// same relative-resolution rules as FSLoader.
type MemoryLoader struct{ files map[string]string }

func NewMemoryLoader(files map[string]string) *MemoryLoader {
	copy := make(map[string]string, len(files))
	for k, v := range files {
		copy[k] = v
	}
	return &MemoryLoader{files: copy}
}

func (l *MemoryLoader) Load(ctx context.Context, r Request) (*Source, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name, err := resolvePath(r)
	if err != nil {
		return nil, err
	}
	text, ok := l.files[name]
	if !ok {
		return nil, &fs.PathError{Op: "load", Path: name, Err: fs.ErrNotExist}
	}
	return New(name, text), nil
}
