package bind2

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type PointerReflect struct {
	*node.Pointer
	item Bind

	validator.Validators
	conversion conversion.Conversions
}

func NewPointerReflect(n node.Node, tags []string) (Bind, bool, error) {

	asserted, ok := n.(*node.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(asserted.Element(), tags)
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	return &PointerReflect{
		Pointer: asserted,
		item:    bind,
	}, true, nil

}

func (this *PointerReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversion.AddConversions(conversions)
	this.conversion = slices.Clip(conversion.FilterConvertible(this.conversion, this.Element().Create()))
}

func (this *PointerReflect) AddConversionsNested(conversions []conversion.Conversion) {

	this.AddConversions(conversions)
	this.item.AddConversionsNested(conversions)

}

func (this *PointerReflect) extractNonNil(target reflect.Value) reflect.Value {

	data := target.Elem()

	if data.IsNil() {
		return reflect.New(this.item.Type())
	}

	return data
}

func (this *PointerReflect) SetConverted(target any, value container.Getter) (bool, error) {

	result, ok, err := this.conversion.Convert(value.Get())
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

	reflect.ValueOf(target).Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *PointerReflect) SetItem(target any, value container.Getter) (bool, error) {

	targetRv := reflect.ValueOf(target)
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

func (this *PointerReflect) Set(rv any, value container.Getter) (bool, error) {

	if len(this.conversion) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetItem(rv, value)
}

func (this *PointerReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Pointer.Type())

}
