package addressable

import (
	"github.com/aeralia/reflection/node/addressable"
	"github.com/aeralia/validator/validator"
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
