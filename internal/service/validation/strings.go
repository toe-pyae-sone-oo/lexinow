package validation

import (
	"errors"
	"fmt"
	"lexinow/internal/errz"
	"lexinow/internal/utils/sliceutil"
	"lexinow/internal/utils/stringutil"
	"net/mail"
	"strings"
)

const (
	NoLimit = -1
)

var RequiredString = func(input string) Validator[string] {
	return Validator[string]{
		condition: func() error {
			if stringutil.IsEmpty(input) {
				return errors.New("must not be an empty string")
			}
			return nil
		},
	}
}

var StringLength = func(input string, min, max int) Validator[string] {
	return Validator[string]{
		condition: func() error {
			var (
				minMsg = ""
				maxMsg = ""
			)
			if min != NoLimit && len(input) < min {
				minMsg = fmt.Sprintf("length must not be less than %d", min)
			}
			if max != NoLimit && len(input) > max {
				maxMsg = fmt.Sprintf("length must not be greater than %d", max)
			}

			msg := strings.Join(sliceutil.Filter([]string{minMsg, maxMsg}, stringutil.IsNotEmpty), errz.MessageSeparator)
			if msg != "" {
				return errors.New(msg)
			}

			return nil
		},
	}
}

var Email = func(email string) Validator[string] {
	return Validator[string]{
		condition: func() error {
			_, err := mail.ParseAddress(email)
			if err != nil {
				return errors.New("not a valid email")
			}
			return nil
		},
	}
}
