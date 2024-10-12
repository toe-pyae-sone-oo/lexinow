package errz

import "fmt"

type Error struct {
	code    Code
	message string
}

func New(code Code, msg string, a ...any) *Error {
	return &Error{
		code:    code,
		message: fmt.Sprintf(msg, a...),
	}
}
