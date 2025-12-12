package errz

import (
	"fmt"
	"lexinow/internal/utils/maputil"
	"strings"
)

const (
	MessageSeparator = " | "
)

type Error struct {
	code    Code
	message string
	details map[string]string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.code, e.message)
}

func (e *Error) Code() Code {
	return e.code
}

func (e *Error) Message() string {
	return e.message
}

func (e *Error) Details() map[string]string {
	return e.details
}

func New(code Code, msg string, a ...any) *Error {
	return &Error{
		code:    code,
		message: fmt.Sprintf(msg, a...),
		details: make(map[string]string),
	}
}

func (e *Error) With(key, value string) *Error {
	e.details[key] = value
	return e
}

// Merge
// joins error messages with separator `|`.
// combines error details. If they have the same field name, subsequent field name will overwrite former ones.
// uses the latest error code. By right, all the errors should have the same error code.
func Merge(errs ...*Error) error {
	var combinedErr *Error
	for _, err := range errs {
		if err == nil {
			continue
		}

		if combinedErr == nil {
			combinedErr = err
		} else {
			combinedErr = &Error{
				code:    err.Code(),
				message: strings.Join([]string{combinedErr.Message(), err.Message()}, MessageSeparator),
				details: maputil.Merge(combinedErr.Details(), err.Details()),
			}
		}
	}

	if combinedErr == nil {
		return nil
	}
	return combinedErr
}
