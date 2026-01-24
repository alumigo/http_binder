package embedded

import (
	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/aeralia/validator/validator"
	"github.com/samber/lo"
)

func Validator[T any](v ...validator.ValidatorT[T]) OptionFn[T] {

	return func(bind bind2.Bind, field *lo.Entry[int, bind2.Field]) error {

		if field != nil {

			field.Value.AddValidators(validator.ValidatorsT[T](v).Validators())

		} else {

			bind.AddValidators(validator.ValidatorsT[T](v).Validators())
		}

		return nil
	}

}
