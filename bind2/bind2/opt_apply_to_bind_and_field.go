package bind2

import (
	"github.com/samber/lo"
)

//func Validator[T](validators ...validator.ValidatorsT[T]) OptionExecutionEvent {
//
//}

func OptApplyToBindAndField(fn func(bind Bind) error) Option {

	return func(bind Bind, l *lo.Entry[int, Field]) error {

		err := fn(bind)
		if err != nil {
			return err
		}

		if l != nil {
			return fn(l.Value)
		}

		return nil

	}
}
