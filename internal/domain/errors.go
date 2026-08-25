// Package domain holds cross-cutting domain primitives shared by all business
// modules — most importantly the sentinel error set that services return and
// the transport layer maps to HTTP status codes (see internal/httpx).
//
// Each business resource has its own sub-package (school, student, ...) that
// depends only on these primitives and its own Repository interface.
package domain

import "errors"

var (
	// ErrNotFound: requested entity does not exist within the tenant scope.
	ErrNotFound = errors.New("resource not found")
	// ErrValidation: request violated a business/validation rule.
	ErrValidation = errors.New("validation error")
	// ErrForbidden: authenticated but not permitted for this action/resource.
	ErrForbidden = errors.New("forbidden")
	// ErrConflict: state conflict (duplicate, illegal transition, etc.).
	ErrConflict = errors.New("conflict")
	// ErrUnauthenticated: missing or invalid credentials.
	ErrUnauthenticated = errors.New("unauthenticated")
)
