package analysis

// OperatingPoint requests the DC operating point.
type OperatingPoint struct{}

func (OperatingPoint) Kind() Kind        { return OperatingPointKind }
func (OperatingPoint) Validate() error   { return nil }
func (a OperatingPoint) Clone() Analysis { return a }
func (OperatingPoint) analysis()         {}
