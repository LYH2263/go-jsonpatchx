package jsonpatchx

import "fmt"

// TestFail wraps a patch test miss as ErrTestFailed for callers using errors.Is.
func TestFail(err error) error {
	if err == nil {
		return fmt.Errorf("%w: test", ErrTestFailed)
	}
	return fmt.Errorf("%w: %v", ErrTestFailed, err)
}
