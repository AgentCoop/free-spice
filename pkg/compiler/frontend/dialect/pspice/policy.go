package pspice

import "free-spice/pkg/compiler/frontend/preprocessor"

// Policy supplies the initial preprocessing conventions. It does not claim
// complete PSpice grammar or semantic compatibility.
type Policy struct{}

func New() Policy                                 { return Policy{} }
func (Policy) Name() string                       { return "pspice" }
func (Policy) Preprocessing() preprocessor.Policy { return preprocessor.DefaultPolicy() }
