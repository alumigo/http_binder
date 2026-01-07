package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/value/container"
)

type Direct[Struct any] struct {
	field reflect.StructField
	index int
}

func NewDirect[Struct any](
	field reflect.StructField,
) []Field[Struct] {

	if field.Anonymous {
		return nil
	}

	return []Field[Struct]{
		&Direct[Struct]{
			field: field,
			index: field.Index[0],
		},
	}
}

func (this *Direct[Struct]) Type() reflect.Type {

	return this.field.Type
}

func (this *Direct[Struct]) Address(f reflect.Value) unsafe.Pointer {

	return this.Field(f).Addr().UnsafePointer()
}

func (this *Direct[Struct]) Field(f reflect.Value) reflect.Value {

	return f.Field(this.index)
}

func (this *Direct[Struct]) ref(target *Struct) any {

	return reflect.ValueOf(target).Elem().Field(this.index).Addr().Interface()

}

func (this *Direct[Struct]) Set(target *Struct, source container.Getter, bindable Bindable) (bool, error) {

	return bindable.Set(this.ref(target), source)

}

func (this *Direct[Struct]) SetDefault(target *Struct, bindable Bindable) (bool, error) {

	return bindable.SetDefault(this.ref(target))

}
