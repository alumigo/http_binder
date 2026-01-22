package embedded

import (
	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/samber/lo"
)

type Validator[T any] struct {
	address    string
	validators validator.ValidatorsT[T]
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

func (this *Validator[T]) Address() string {

	return this.address
}

func (this *Validator[T]) Apply(bind bind2.Bind, field *lo.Entry[int, bind2.Field]) error {

	if field != nil {

		field.Value.AddValidators(this.validators.Validators())

	} else {

		bind.AddValidators(this.validators.Validators())
	}

	return nil
}
