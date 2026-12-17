package analysis

// SweepMode identifies an AC frequency sampling strategy, independent of
// dialect keyword spelling.
type SweepMode uint8

const (
	InvalidSweepMode SweepMode = iota
	LinearSweep
	DecadeSweep
	OctaveSweep
)

// Valid reports whether the mode is a supported sampling strategy.
func (m SweepMode) Valid() bool {
	switch m {
	case LinearSweep, DecadeSweep, OctaveSweep:
		return true
	default:
		return false
	}
}

// String returns the canonical name for display; not a netlist parser.
func (m SweepMode) String() string {
	switch m {
	case LinearSweep:
		return "lin"
	case DecadeSweep:
		return "dec"
	case OctaveSweep:
		return "oct"
	default:
		return "invalid"
	}
}
