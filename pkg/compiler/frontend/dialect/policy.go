package dialect

import "free-spice/pkg/compiler/frontend/preprocessor"

// Dialect exposes only policies implemented by the current frontend.
// Expression, library section and semantic policies will be introduced
// with their corresponding stages.
type Dialect interface {
	Name() string
	Preprocessing() preprocessor.Policy
}
