package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type EmbeddedField[Struct any] struct {
	assigner Field[Struct]
	index    int
}

func NewEmbeddedField[Struct any](field reflect.StructField) []Field[Struct] {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() == reflect.Pointer {
		return nil
	}

	fields := Auto[Struct](field.Type)

	return lo.Map(fields, func(item Field[Struct], _ int) Field[Struct] {

		return &EmbeddedField[Struct]{
			assigner: item,
			index:    field.Index[0],
		}
	})

}

func (this *EmbeddedField[Struct]) Type() reflect.Type {

	return this.assigner.Type()
}

func (this *EmbeddedField[Struct]) Address(f reflect.Value) unsafe.Pointer {

	return this.Field(f).Addr().UnsafePointer()
}

func (this *EmbeddedField[Struct]) Field(f reflect.Value) reflect.Value {

	return this.assigner.Field(
		f.Field(this.index),
	)
}

func (this *EmbeddedField[Struct]) Ref(c *Struct) any {

	return this.Field(reflect.ValueOf(c).Elem()).Addr().Interface()

}

func (this *EmbeddedField[Struct]) Set(target *Struct, source container.Getter, setter Bindable) (bool, error) {

	return setter.Set(this.Ref(target), source)
}

func (this *EmbeddedField[Struct]) SetDefault(target *Struct, bindable Bindable) (bool, error) {

	return bindable.SetDefault(this.Ref(target))

}
