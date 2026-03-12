package errors

import (
	"errors"
)

var (
	// Validation
	ErrIsNotDigit         = errors.New("value is not digit")
	ErrIsNotPositiveDigit = errors.New("value must be positive digit")

	// General
	ErrBadRequest = errors.New("invalid request data")
	ErrForbidden  = errors.New("user have no permissions for the resource")
	ErrConflict   = errors.New("resource conflict")
	ErrCycleTree  = errors.New("department tree cycle")

	// Database
	ErrRecordNotFound = errors.New("record no found")
	ErrDuplicatedKey  = errors.New("dublicated key")
)
