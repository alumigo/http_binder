package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/validator/validator"
)

func Validator[T any](v ...validator.ValidatorT[T]) OptionFn[T] {

	return func(bind binder.Bind /*, field *lo.Entry[int, binder.Field]*/) error {

		//if field != nil {
		//
		//	field.Value.AddValidators(validator.ValidatorsT[T](v).Validators())
		//
		//} else {

		bind.AddValidators(validator.ValidatorsT[T](v).Validators())
		//}

		return nil
	}

}
