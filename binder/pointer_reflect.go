package binder

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

type PointerReflect struct {
	*node.Pointer
	item Bind

	validators
	conversions
	//ComposeBase
	ComposeExecution
}

func (this *PointerReflect) AddPreExecution(fn ...OptionExecutionEvent) {
	//TODO implement me
	panic("implement me")
}

func NewPointerReflect(n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &PointerReflect{
		Pointer: asserted,
		item:    bind,
	}

	return result, true, nil

}

func (this *PointerReflect) Element() node.Node {

	return this.item
}

func (this *PointerReflect) Validate(target any) error {

	if len(this.validators) > 0 {
		return nil
	}

	rv := reflect.ValueOf(target)
	return this.validators.Validate(rv.Elem().Interface())
}

func (this *PointerReflect) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *PointerReflect) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	return this.item.OptionRecursive(options...)
}

func (this *PointerReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(conversion.FilterType(this.conversions, this.Create()))
}

func (this *PointerReflect) extractNonNil(target reflect.Value) reflect.Value {

	data := target.Elem()

	if data.IsNil() {
		return reflect.New(this.item.Type())
	}

	return data
}

func (this *PointerReflect) SetConverted(target reflect.Value, value container.Get) (bool, error) {

	result, ok, err := this.conversions.Convert(value.Get())
	if err != nil {
		return false, err
	}
	if !ok {
		return this.SetItem(target, value)
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	target.Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *PointerReflect) ConcreteNode() node.Node {

	return this.item
}

func (this *PointerReflect) SetItem(targetRv reflect.Value, value container.Get) (bool, error) {

	rv := this.extractNonNil(targetRv)

	ok, err := this.item.Set(rv.Interface(), value)
	if err != nil {
		return false, err
	}

	err = this.Validate(rv.Interface())
	if ok {
		targetRv.Elem().Set(rv)
	}

	return ok, nil

}

func (this *PointerReflect) Set(dest any, value container.Get) (bool, error) {

	rv := reflect.ValueOf(dest)
	if len(this.conversions) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetItem(rv, value)
}

func (this *PointerReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Pointer.Type())

}

//func (this *PointerReflect) Schema() schema.Schema {
//
//	return schema.Schema{}
//
//	//s := this.item.Schema()
//	//s.Pointer = true
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//return s
//}
