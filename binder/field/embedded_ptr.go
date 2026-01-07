package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/value/container"
)

type EmbeddedPtr[Struct any] struct {
	field Field[Struct]
	index int
}

func NewEmbeddedPtr[Struct any](field reflect.StructField) []Field[Struct] {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() != reflect.Pointer {
		return nil
	}

	result := &EmbeddedPtr[Struct]{
		index: field.Index[0],
		field: &Embedded[Struct]{
			field: field,
			index: field.Index[0],
		},
	}

	return []Field[Struct]{result}
}

func (this *EmbeddedPtr[Struct]) Type() reflect.Type {

	return this.field.Type()
}

func (this *EmbeddedPtr[Struct]) Address(f reflect.Value) unsafe.Pointer {

	return this.Field(f).Addr().UnsafePointer()

}

func (this *EmbeddedPtr[Struct]) Field(f reflect.Value) reflect.Value {

	return this.field.Field(f)

}

func (this *EmbeddedPtr[Struct]) Ref(c *Struct) any {

	return reflect.ValueOf(c).Elem().Field(this.index).Addr().Interface()
}

func (this *EmbeddedPtr[Struct]) Set(c *Struct, v container.Getter, suffix Bindable) (bool, error) {

	return suffix.Set(this.Ref(c), v)
}

func (this *EmbeddedPtr[Struct]) SetDefault(c *Struct, suffix Bindable) (bool, error) {

	return suffix.SetDefault(this.Ref(c))

}
