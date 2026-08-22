package jsonpatchx

import "errors"

var (
	ErrClosed     = errors.New("jsonpatchx: closed")
	ErrInvalid    = errors.New("jsonpatchx: invalid")
	ErrNotFound   = errors.New("jsonpatchx: not found")
	ErrConflict   = errors.New("jsonpatchx: conflict")
	ErrTestFailed = errors.New("jsonpatchx: test failed")
)
