package binder

import (
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

type FieldReflect struct {
	nodeField

	ComposeBind
}

func NewFieldReflect(field node.Field) (*FieldReflect, bool, error) {

	bind, ok, err := Auto(field.Element())
	if !ok || err != nil {
		return nil, ok, err
	}

	result := &FieldReflect{
		nodeField:   field,
		ComposeBind: bind,
	}

	return result, true, nil
}

func (this *FieldReflect) SetReflect(dest reflect.Value, value container.Get) (ok bool, err error) {

	ptr := this.nodeField.StructField(dest.Elem()).Addr().Interface()
	return this.ComposeBind.Set(ptr, value)
}

// func (this *FieldReflect) Schema() schema.Schema {
//
//		return this.ComposeBind.Schema()
//	}
func (this *FieldReflect) Option(options ...node.Option) error {

	return this.ComposeBind.Option(options...)
}

func (this *FieldReflect) Element() node.Node {

	return this.ComposeBind.(node.Node)
}

func (this *FieldReflect) OptionRecursive(options ...node.Option) error {

	return this.ComposeBind.OptionRecursive(options...)
}

func (this *FieldReflect) ValidateReflect(dest reflect.Value) (err error) {

	ptr := this.nodeField.StructField(dest.Elem()).Addr().Interface()
	_ = ptr
	val := this.nodeField.StructField(dest.Elem()).Interface()
	return this.ComposeBind.Validate(val)

	//ptr := this.nodeField.StructField(dest.Elem()).Addr().Interface()
	//return this.ComposeBind.Validate(ptr)
}

func (this *FieldReflect) Set(dest any, value container.Get) (ok bool, err error) {

	return this.SetReflect(reflect.ValueOf(dest), value)

}

func (this *FieldReflect) ConcreteNode() node.Node {

	return this
}

func (this *FieldReflect) PreExecute(dest any) (err error) {

	return this.ComposeBind.PreExecute(reflect.ValueOf(dest))

}

func (this *FieldReflect) PostExecute(dest any) (err error) {

	return this.ComposeBind.PostExecute(reflect.ValueOf(dest))

}
