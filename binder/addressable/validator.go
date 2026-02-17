package addressable

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/addressable"
	"github.com/aeralia/validator/validator"
)

//type EmbeddedValidator interface {
//	EmbeddedValidator() []node.AddressableOption
//}
//
//func ValidatorFactory(a any) ([]node.AddressableOption, bool) {
//
//	v, ok := a.(EmbeddedValidator)
//	if ok {
//		return v.EmbeddedValidator(), true
//	}
//
//	return nil, false
//}
//
//func ValidatorResolver(node node.Node) error {
//
//	return embedded.OptionStructField(ValidatorFactory)(node)
//}

type Validator[T any] struct {
	addressable.Addressable
	validator.ValidatorsT[T]
}

func NewValidator[T any](
	field *T,
	validators ...validator.ValidatorT[T],
) *Validator[T] {

	result := &Validator[T]{
		Addressable: addressable.NewPointer(field),
		ValidatorsT: validators,
	}

	return result
}

func (this *Validator[T]) Apply(n node.Node) error {

	bind, ok := n.(binder.Bind)
	if ok {
		bind.AddValidators(this.Validators())
	}

	return nil
}
