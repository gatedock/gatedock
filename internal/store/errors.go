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

// ErrManaged is returned when a write targets an app-provided (managed_by) role.
var ErrManaged = errors.New("app-provided role is immutable")

// ImmutableRoleError describes a rejected write against an app-managed role.
type ImmutableRoleError struct {
	AppID  string
	Action string
}

func (e ImmutableRoleError) Error() string {
	app := e.AppID
	if app == "" {
		app = "a Docked App"
	}
	action := e.Action
	if action == "" {
		action = "edit"
	}
	return "cannot " + action + " app-provided role managed by " + app
}

func (e ImmutableRoleError) Unwrap() error { return ErrManaged }

// ErrBuiltIn is returned when a write targets a built-in Anonymous or Authenticated role.
var ErrBuiltIn = errors.New("built-in role is immutable")

// BuiltInRoleError describes a rejected write against a built-in system role.
type BuiltInRoleError struct {
	Name   string
	Action string
}

func (e BuiltInRoleError) Error() string {
	name := e.Name
	if name == "" {
		name = "system"
	}
	action := e.Action
	if action == "" {
		action = "edit"
	}
	return "cannot " + action + " built-in role " + name
}

func (e BuiltInRoleError) Unwrap() error { return ErrBuiltIn }
