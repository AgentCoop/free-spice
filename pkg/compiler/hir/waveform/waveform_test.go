package waveform_test

import (
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/waveform"

	"errors"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
	"testing"
)

func TestWaveformValidation(t *testing.T) {
	zero, one := value.Number(0), value.Number(1)
	for _, w := range []waveform.Waveform{
		waveform.Pulse{InitialValue: zero, PulsedValue: one, Width: value.Expression(expression.Var("TON"))},
		waveform.Sine{Offset: zero, Amplitude: one},
		waveform.Exponential{InitialValue: zero, PulsedValue: one},
		waveform.PWL{Points: []waveform.Point{{Time: zero, Value: one}, {Time: zero, Value: zero}}},
	} {
		if err := checkWaveform(w); err != nil {
			t.Fatal(err)
		}
		if err := checkWaveform(waveform.Clone(w)); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		w    waveform.Waveform
		path validation.Path
	}{
		{waveform.Pulse{}, "InitialValue"},
		{waveform.Sine{Offset: zero}, "Amplitude"},
		{waveform.Exponential{InitialValue: zero, PulsedValue: one, FallDelay: (*value.Number)(nil)}, "FallDelay"},
		{waveform.PWL{}, "Points"},
		{waveform.PWL{Points: []waveform.Point{{Time: zero}}}, "Points[0].Value"},
	} {
		var e *validation.ValidationError
		if err := checkWaveform(tc.w); !errors.As(err, &e) || e.Path != validation.CircuitPath.Design().Device(0).Field("Waveform").Field(string(tc.path)) {
			t.Fatal(err, tc.path)
		}
	}
	if checkWaveform((*waveform.Pulse)(nil)) == nil || checkWaveform(&waveform.Pulse{InitialValue: zero, PulsedValue: one}) == nil {
		t.Fatal("pointer waveform accepted")
	}
}

func checkWaveform(w waveform.Waveform) error {
	return hir.CheckIntegrity(hir.Program{Circuit: hir.Circuit{Design: hir.Design{Network: hir.Network{Devices: []device.Device{device.IndependentSource{Output: device.VoltageOutput, Positive: reference.Net{Name: "IN"}, Negative: reference.Ground(), Waveform: w}}}}}})
}
