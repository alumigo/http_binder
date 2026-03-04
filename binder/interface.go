package binder

import (
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"reflect"
)

type Interface[T any] struct {
	*node.Interface

	validatorsT[T]
	conversionsT[T]

	ComposeIsSettableType[T]
	ComposeExecution
}

func NewInterface[T any](n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Interface)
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

func (this *Interface[T]) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *Interface[T]) OptionRecursive(options ...node.Option) error {

	return this.Option(options...)

}

func (this *Interface[T]) ConcreteNode() node.Node {

	return this
}

func (this *Interface[T]) SetT(rv *T, value container.Get) (bool, error) {

	result, ok, err := this.ConvertT(value.Get())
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

func (this *Interface[T]) Set(rv any, value container.Get) (bool, error) {

	return this.SetT(rv.(*T), value)
}
