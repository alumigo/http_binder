package binder

import (
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	//"github.com/aeralia/value/schema"
)

type Pointer[T any] struct {
	*node.Pointer
	item BindT[T]

	validatorsT[*T]
	conversionsT[*T]
	//ComposeBaseT[*T]

	//validator.ValidatorsT[*T]
	//conversion.ConversionsT[*T]
	ComposeIsSettableType[*T]
	ComposeExecution
}

func NewPointer[T any](n node.Node) (Bind, bool, error) {

	pointer, ok := n.(*node.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(pointer.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	assert, ok := bind.(BindT[T])
	if !ok {
		return nil, false, nil
	}

	result := &Pointer[T]{
		Pointer: pointer,
		item:    assert,
	}

	return result, true, nil

}

func (this *Pointer[T]) extractNonNil(target **T) *T {

	data := *target

	if data == nil {
		return new(T)
	}

	return data
}

func (this *Pointer[T]) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *Pointer[T]) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	return this.item.OptionRecursive(options...)
}

func (this *Pointer[T]) SetConversion(target **T, value container.Get) (bool, error) {

	result, ok, err := this.ConvertT(value.Get())
	if err != nil {
		return false, err
	}
	if !ok {

		// fall back to iterator
		return this.SetElement(target, value)
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	*target = result

	return true, nil
}

func (this *Pointer[T]) SetElement(target **T, value container.Get) (bool, error) {

	data := this.extractNonNil(target)

	ok, err := this.item.SetT(data, value)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return true, nil

}

func (this *Pointer[T]) SetT(target **T, value container.Get) (bool, error) {

	if len(this.conversionsT) > 0 {

		return this.SetConversion(target, value)
	}

	return this.SetElement(target, value)

}

func (this *Pointer[T]) ConcreteNode() node.Node {

	return this.item
}

func (this *Pointer[T]) Element() node.Node {

	return this.item
}

func (this *Pointer[T]) Set(rv any, value container.Get) (bool, error) {

	return this.SetT(rv.(**T), value)
}

//func (this *Pointer[T]) Schema() schema.Schema {
//
//	return schema.Schema{}
//
//	//s := this.item.Schema()
//	//s.Pointer = true
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//return s
//}
