package analysis

// Kind identifies an analysis family. The concrete type determines its kind.
type Kind string

const (
	OperatingPointKind Kind = "op"
	DCKind             Kind = "dc"
	ACKind             Kind = "ac"
	TransientKind      Kind = "transient"
	NoiseKind          Kind = "noise"
)
