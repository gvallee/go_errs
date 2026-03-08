package goerrs

import (
	"errors"
	"fmt"
)

// Code classifies an error in a machine-readable way.
type Code string

// Error wraps an underlying error with operation and code metadata.
type Error struct {
	Op   string
	Code Code
	Err  error
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}

	op := e.Op
	code := string(e.Code)
	cause := ""
	if e.Err != nil {
		cause = e.Err.Error()
	}

	switch {
	case op != "" && code != "" && cause != "":
		return fmt.Sprintf("%s: [%s]: %s", op, code, cause)
	case op != "" && code != "":
		return fmt.Sprintf("%s: [%s]", op, code)
	case op != "" && cause != "":
		return fmt.Sprintf("%s: %s", op, cause)
	case code != "" && cause != "":
		return fmt.Sprintf("[%s]: %s", code, cause)
	case op != "":
		return op
	case code != "":
		return fmt.Sprintf("[%s]", code)
	case cause != "":
		return cause
	default:
		return "error"
	}
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func Wrap(op string, code Code, err error) error {
	if err == nil {
		return nil
	}
	if op == "" && code == "" {
		return err
	}
	return &Error{Op: op, Code: code, Err: err}
}

func IsCode(err error, code Code) bool {
	if err == nil || code == "" {
		return false
	}

	for current := err; current != nil; current = errors.Unwrap(current) {
		var wrapped *Error
		if errors.As(current, &wrapped) && wrapped.Code == code {
			return true
		}
	}

	return false
}

func CodeOf(err error) (Code, bool) {
	if err == nil {
		return "", false
	}

	for current := err; current != nil; current = errors.Unwrap(current) {
		var wrapped *Error
		if errors.As(current, &wrapped) && wrapped.Code != "" {
			return wrapped.Code, true
		}
	}

	return "", false
}