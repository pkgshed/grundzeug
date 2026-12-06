package cliapp

import (
	"errors"
	"fmt"
)

// UsageError is a mistake in how the command line was used, such as an
// option that takes no value. A program exits with ExitUsage for it, and
// the help below it points to the usage of the program.
type UsageError struct {
	Err error
}

func (e *UsageError) Error() string { return e.Err.Error() }
func (e *UsageError) Unwrap() error { return e.Err }

// Usagef formats a usage error, as fmt.Errorf formats an error.
func Usagef(format string, args ...any) error {
	//nolint:err113 // The message of a usage error is the mistake itself, which no caller compares.
	return &UsageError{Err: fmt.Errorf(format, args...)}
}

// IsUsage reports whether an error, or one that it wraps, is a usage
// error.
func IsUsage(err error) bool {
	_, ok := errors.AsType[*UsageError](err)

	return ok
}
