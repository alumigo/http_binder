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
	ComposeExecution
}

func (this *PointerReflect) AddPreExecution(fn ...OptionExecutionEvent) {
	//TODO implement me
	panic("implement me")
}

func NewPointerReflect(n node.Node /*, options []Option*/) (Bind, bool, error) {

	asserted, ok := n.(*node.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(asserted.Element() /*, options*/)
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &PointerReflect{
		Pointer: asserted,
		item:    bind,
	}

	return result, true, nil
	//return result, true, result.ApplyOption(options)

}

func (this *PointerReflect) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

func (this *PointerReflect) ApplyOptionsRecursively(options ...Option) error {

	err := this.ApplyOption(options...)
	if err != nil {
		return err
	}

	return this.item.ApplyOptionsRecursively(options...)
}

func (this *PointerReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversion.AddConversions(conversions)
	this.conversion = slices.Clip(conversion.FilterType(this.conversion, this.Create()))
}

//func (this *PointerReflect) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//	this.item.AddConversionsNested(conversions)
//
//}

func (this *PointerReflect) extractNonNil(target reflect.Value) reflect.Value {

	data := target.Elem()

	if data.IsNil() {
		return reflect.New(this.item.Type())
	}

	return data
}

func (this *PointerReflect) SetConverted(target reflect.Value, value container.Getter) (bool, error) {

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

	target.Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *PointerReflect) SetItem(targetRv reflect.Value, value container.Getter) (bool, error) {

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

func (this *PointerReflect) Set(dest any, value container.Getter) (bool, error) {

	rv := reflect.ValueOf(dest)
	if len(this.conversion) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetItem(rv, value)
}

func (this *PointerReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Pointer.Type())

}
