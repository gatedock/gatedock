package store

import "errors"

// ErrNotFound is returned when a record does not exist.
var ErrNotFound = errors.New("not found")

// ErrTokenRevoked is returned when a Bearer token exists but has been revoked.
var ErrTokenRevoked = errors.New("token revoked")
