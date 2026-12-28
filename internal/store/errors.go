package store

import "errors"

// ErrNotFound is returned when a record does not exist.
var ErrNotFound = errors.New("not found")

// ErrTokenRevoked is returned when a Bearer token exists but has been revoked.
var ErrTokenRevoked = errors.New("token revoked")

// ErrCycle is returned when a principal edge write would create a cycle.
var ErrCycle = errors.New("principal graph cycle")

// ErrInvalidPath is returned when a grant or scope path contains forbidden characters.
var ErrInvalidPath = errors.New("invalid permission path")
