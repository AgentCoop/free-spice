package waveform

import "free-spice/pkg/compiler/hir/value"

// Point declares a time/value sample.
type Point struct{ Time, Value value.Numeric }

// PWL describes piecewise-linear interpolation. Ordering and ranges are checked after evaluation.
type PWL struct{ Points []Point }

func (PWL) waveform() {}
func (pt Point) fields() []field {
	return []field{{"Time", pt.Time, false}, {"Value", pt.Value, false}}
}
func (p PWL) Clone() Waveform { p.Points = append([]Point(nil), p.Points...); return p }
