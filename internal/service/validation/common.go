package validation

import (
	"errors"
	"lexinow/internal/errz"
	"lexinow/internal/utils/sliceutil"
	"strings"
)

type Validator[T any] struct {
	condition func() error
}

func (v Validator[T]) Validate() error {
	if v.condition == nil {
		return nil
	}
	return v.condition()
}

func (v Validator[T]) And(validators ...Validator[T]) Validator[T] {
	return And(v, And(validators...))
}

func And[T any](validators ...Validator[T]) Validator[T] {
	return Validator[T]{
		condition: func() error {
			validationErrs := sliceutil.Map(append(validators), Validator[T].Validate)
			validationErrs = sliceutil.Filter(validationErrs, func(err error) bool {
				return err != nil
			})
			msg := strings.Join(sliceutil.Map(validationErrs, error.Error), errz.MessageSeparator)
			if msg != "" {
				return errors.New(msg)
			}
			return nil
		},
	}
}
