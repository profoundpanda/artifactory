package domain

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("sign-in required")
	ErrForbidden    = errors.New("permission denied")
	ErrConflict     = errors.New("conflict")
	ErrInvalid      = errors.New("invalid request")
	ErrTooLarge     = errors.New("too large")
	ErrStorageFull  = errors.New("storage is almost full")
	ErrRateLimited  = errors.New("too many requests")
)

// Error carries a user-facing message while still matching a sentinel with errors.Is.
type Error struct {
	Kind    error
	Message string
}

func (e *Error) Error() string { return e.Message }
func (e *Error) Unwrap() error { return e.Kind }

func NewError(kind error, msg string) error { return &Error{Kind: kind, Message: msg} }
