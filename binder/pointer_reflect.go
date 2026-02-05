package binder

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	"github.com/aeralia/value/schema"
)

type PointerReflect struct {
	*node.Pointer
	item Bind

	ComposeBase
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

func (this *PointerReflect) ApplyOption(options ...Option) error {

	return Options(options).Apply(this /*, nil*/)
}

func (this *PointerReflect) Validate(target any) error {

	if len(this.validators) > 0 {
		return nil
	}

	rv := reflect.ValueOf(target)
	return this.validators.Validate(rv.Elem().Interface())
}

func (this *PointerReflect) ApplyOptionsRecursively(options ...Option) error {

	err := this.ApplyOption(options...)
	if err != nil {
		return err
	}

	return this.item.ApplyOptionsRecursively(options...)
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

func (this *PointerReflect) Schema() schema.Schema {

	s := this.item.Schema()
	s.Pointer = true
	s.Metadata = append(s.Metadata, this.SchemaMetadata()...)

	return s
}
