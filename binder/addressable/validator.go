package addressable

import (
	"github.com/alumigo/schema/addressable"
	"github.com/alumigo/validator/validator"
)

type Validator interface {
	addressable.Addressable
	Validators() []validator.Validator
}

type ValidatorStd[T any] struct {
	addressable.Addressable
	validator.ValidatorsT[T]
}

func NewValidator[T any](
	field *T,
	validators ...validator.ValidatorT[T],
) *ValidatorStd[T] {

	result := &ValidatorStd[T]{
		Addressable: addressable.NewPointer(field),
		ValidatorsT: validators,
	}

	return result
}
