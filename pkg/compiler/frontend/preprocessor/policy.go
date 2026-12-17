package preprocessor

// Policy describes the physical-line syntax accepted by a preprocessing
// pass. Comment marker strings are sets of single-byte ASCII characters.
// A zero Continuation disables continuation folding. An empty marker set
// disables that comment form. Quotes and balanced groups protect inline
// comments. Policy is a value and contains no mutable shared state.
type Policy struct {
	FullLineComments      string
	InlineComments        string
	Continuation          byte
	ContinuationColumnOne bool
}

// DefaultPolicy returns the initial SPICE preprocessing conventions.
// It is not a claim of full PSpice dialect compatibility.
func DefaultPolicy() Policy {
	return Policy{FullLineComments: "*;", InlineComments: ";", Continuation: '+'}
}

// Options controls a single source preprocessing pass. A nil Policy selects
// DefaultPolicy; a nonnil zero policy disables comment and continuation syntax.
type Options struct {
	FirstLineIsTitle bool
	Policy           *Policy
}
