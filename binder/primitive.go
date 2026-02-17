package binder

import (
	"reflect"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/number/number"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

type Primitive[T number.Number | bool | string | rune] struct {
	*node.Primitive[T]

	ComposeBaseT[T]

	//validator.ValidatorsT[T]
	//conversion.ConversionsT[T]
	ComposeIsSettableType[T]
	ComposeExecution
}

func NewPrimitive[T number.Number | bool | string | rune](n node.Node /*, options []Option*/) (Bind, bool, error) {

	if reflect.TypeFor[T]() != n.Type() {
		return nil, false, nil
	}

	result := &Primitive[T]{
		Primitive: n.(*node.Primitive[T]),
	}

	return result, true, nil

}

func (this *Primitive[T]) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *Primitive[T]) OptionRecursive(options ...node.Option) error {

	return this.Option(options...)
}

func (this *Primitive[T]) SetT(rv *T, value container.Get) (bool, error) {

	raw := value.Get()
	result, ok, err := this.conversions.ConvertT(raw)
	if err != nil {
		return false, err
	}

	if !ok {
		var zero T
		return false, errors.NewTypeFromValue(zero, raw, nil)
	}

	*rv = result

	err = this.validators.ValidateT(result)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (this *Primitive[T]) Set(rv any, value container.Get) (bool, error) {

	return this.SetT(rv.(*T), value)
}

func (this *Primitive[T]) ConcreteNode() node.Node {

	return this
}

//func (this *Primitive[T]) Schema() schema.Schema {
//
//	//s := this.Primitive.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//return s
//
//	return schema.Schema{}
//}
