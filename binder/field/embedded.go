package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/value/container"
)

type Embedded[Struct any] struct {
	field reflect.StructField
	index int
}

func NewEmbedded[Struct any](field reflect.StructField) []Field[Struct] {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() == reflect.Pointer {
		return nil
	}

	result := &Embedded[Struct]{
		field: field,
		index: field.Index[0],
	}

	return []Field[Struct]{result}
}

func (this *Embedded[Struct]) Type() reflect.Type {

	return this.field.Type
}

func (this *Embedded[Struct]) Address(f reflect.Value) unsafe.Pointer {

	return this.Field(f).Addr().UnsafePointer()
}

func (this *Embedded[Struct]) Field(f reflect.Value) reflect.Value {

	return f.Field(this.index)
}

func (this *Embedded[Struct]) ref(target *Struct) any {

	return reflect.ValueOf(target).Elem().Field(this.index).Addr().Interface()
}

func (this *Embedded[Struct]) Set(target *Struct, source container.Getter, bindable Bindable) (bool, error) {

	return bindable.Set(this.ref(target), source)

}

func (this *Embedded[Struct]) SetDefault(target *Struct, bindable Bindable) (bool, error) {

	return bindable.SetDefault(this.ref(target))

}
