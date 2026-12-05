package domain

import "errors"

var (
	ErrNotFound            = errors.New("not found")
	ErrForbidden           = errors.New("forbidden")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrConflict            = errors.New("conflict")
	ErrValidation          = errors.New("validation")
	ErrSoldOut             = errors.New("sold out")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

// Error is a user-facing failure. Kind is one of the sentinels above.
type Error struct {
	Kind error
	Msg  string
}

func (e *Error) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	if e.Kind != nil {
		return e.Kind.Error()
	}
	return "error"
}

func (e *Error) Unwrap() error { return e.Kind }

func E(kind error, msg string) error {
	return &Error{Kind: kind, Msg: msg}
}
