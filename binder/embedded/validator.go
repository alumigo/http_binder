package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/validator/validator"
	"github.com/samber/lo"
)

type Validator[T any] struct {
	Addressable
}

func NewValidator[T any](field *T, validators ...validator.ValidatorT[T]) *Validator[T] {

	option := lo.Map(validators, func(item validator.ValidatorT[T], index int) validator.Validator {
		return item
	})

	result := &Validator[T]{
		Addressable: NewOption(field, binder.OptValidator(option...)),
	}

	return result
}
