package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/schema"
)

type Interface[T any] struct {
	*schema.Interface

	validatorsT[T]
	//conversionsT[T]

	ComposeIsSettableType[T]
	ComposeExecution
	ComposeConversion[T]
}

func NewInterface[T any](n schema.Node) (Bind, bool, error) {

	asserted, ok := n.(*schema.Interface)
	if !ok {
		return nil, false, nil
	}

	if reflect.TypeFor[T]() != asserted.Type() {
		return nil, false, nil
	}

	result := &Interface[T]{
		Interface: asserted,
	}

	return result, true, nil
}

func (this *Interface[T]) Option(options ...schema.Option) error {

	return schema.Observers(options).Observe(this)
}

func (this *Interface[T]) OptionRecursive(options ...schema.Option) error {

	return this.Option(options...)

}

func (this *Interface[T]) ConcreteNode() schema.Node {

	return this
}

func (this *Interface[T]) SetT(rv *T, value container.GetAny) (bool, error) {

	result, ok, err := this.Conversion.Convert(value.GetAny())
	if err != nil {
		return false, err
	}

	if ok {
		*rv = result

		err = this.Validate(result)
		if err != nil {
			return false, err
		}

		return true, nil

	}

	return false, nil
}

func (this *Interface[T]) Set(rv any, value container.GetAny) (bool, error) {

	return this.SetT(rv.(*T), value)
}
