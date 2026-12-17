package analysis

// AC requests a small-signal frequency response.
type AC struct {
	Sweep FrequencySweep
}

func (AC) Kind() Kind        { return ACKind }
func (a AC) Validate() error { return at("Sweep", a.Sweep.Validate()) }
func (a AC) Clone() Analysis { return a }
func (AC) analysis()         {}
