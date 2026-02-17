package binder

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	//"github.com/aeralia/value/schema"
)

type Interface[T any] struct {
	*node.Interface

	ComposeBaseT[T]
	//validator.ValidatorsT[T]
	//conversion.ConversionsT[T]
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

func (this *Interface[T]) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)

	return
}

//func (this *Interface[T]) Validate(target any) error {
//
//	return this.ValidateT(target.(*T))
//}
//
//func (this *Interface[T]) ValidateT(target *T) error {
//
//	return this.validators.ValidateT(*target)
//}

func (this *Interface[T]) ConcreteNode() node.Node {

	return this
}

func (this *Interface[T]) SetT(rv *T, value container.Get) (bool, error) {

	result, ok, err := this.conversions.ConvertT(value.Get())
	if err != nil {
		return false, err
	}

	if ok {
		*rv = result

		err = this.validators.Validate(result)
		if err != nil {
			return false, err
		}

		return true, nil

	}

	err = this.validators.Validate(result)
	if err != nil {
		return false, err
	}

	return false, nil
}

func (this *Interface[T]) Set(rv any, value container.Get) (bool, error) {

	return this.SetT(rv.(*T), value)
}

//func (this *Interface[T]) Schema() schema.Schema {
//
//	//s := this.Interface.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//return s
//
//	return schema.Schema{}
//}
