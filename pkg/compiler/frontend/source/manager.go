package source

import "fmt"

// Manager owns source snapshots for one compilation. It is not concurrent.
type Manager struct {
	sources []*Source
	byName  map[string]ID
}

func NewManager() *Manager { return &Manager{byName: make(map[string]ID)} }

// Add interns a source by canonical origin and content. Changed content
// creates a new snapshot without invalidating existing IDs.
func (m *Manager) Add(src *Source) (*Source, error) {
	if src == nil || src.Name() == "" {
		return nil, fmt.Errorf("source requires a nonempty origin")
	}
	if m.byName == nil {
		m.byName = make(map[string]ID)
	}
	if old, ok := m.Lookup(src.Name()); ok && old.Text() == src.Text() {
		return old, nil
	}
	copy := *src
	copy.id = ID(len(m.sources) + 1)
	m.sources = append(m.sources, &copy)
	m.byName[copy.Name()] = copy.id
	return &copy, nil
}

func (m *Manager) Get(id ID) (*Source, bool) {
	if id == 0 || uint64(id) > uint64(len(m.sources)) {
		return nil, false
	}
	return m.sources[int(id)-1], true
}

func (m *Manager) Lookup(origin string) (*Source, bool) { return m.Get(m.byName[origin]) }

func (m *Manager) Sources() []*Source { return append([]*Source(nil), m.sources...) }
