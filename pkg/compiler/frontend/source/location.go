package source

import "fmt"

// ID identifies an immutable source snapshot within one source session.
// Zero denotes an unmanaged source.
type ID uint64

// Position is a byte offset and a one-based physical line and byte column.
type Position struct {
	SourceID ID     `json:"source_id,omitempty"`
	File     string `json:"file"`
	Offset   int    `json:"offset"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
}

// Span is a half-open range in an original source file.
type Span struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func (p Position) String() string { return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column) }
