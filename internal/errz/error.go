package errz

import "fmt"

type Error struct {
	code    Code
	message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.code, e.message)
}

func New(code Code, msg string, a ...any) *Error {
	return &Error{
		code:    code,
		message: fmt.Sprintf(msg, a...),
	}
}
