package bind2

import (
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/samber/lo"
)

type Validator[T any] struct {
	address    string
	validators []validator.ValidatorT[T]
}

func NewValidator[T any](field *T, validators ...validator.ValidatorT[T]) *Validator[T] {

	result := &Validator[T]{
		validators: validators,
	}

	addr, ok := node.NewAddressFromPointer(field)
	if ok {
		result.address = addr.Identifier()
	}

	return result
}

func (v *Validator[T]) Address() string {

	return v.address
}

func (v *Validator[T]) Apply(bind Bind, field *lo.Entry[int, Field]) error {

	return nil
}
