package validation

import (
	"errors"
	"fmt"
)

// ValidationError associates structural validation with a source-independent
// occurrence path. Paths are relative when validating an individual object,
// and rooted at Circuit or Modules[i] when validating a Program. Other
// source-independent specifications can compose their own roots.
type ValidationError struct {
	Path Path
	Err  error
}

func (e *ValidationError) Error() string {
	if e.Path == "" {
		return e.Err.Error()
	}
	return fmt.Sprintf("%s: %v", e.Path, e.Err)
}
func (e *ValidationError) Unwrap() error { return e.Err }

// At prefixes a nested structural error with its containing occurrence.
func At(path Path, err error) error {
	if err == nil {
		return nil
	}
	var nested *ValidationError
	if errors.As(err, &nested) {
		if nested.Path != "" {
			path = path.Field(string(nested.Path))
		}
		err = nested.Err
	}
	return &ValidationError{Path: path, Err: err}
}
