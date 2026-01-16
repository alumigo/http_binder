package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type EmbeddedPtrField[Struct any] struct {
	field Field[Struct]
	index int
}

func NewEmbeddedPtrField[Struct any](field reflect.StructField) []Field[Struct] {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() != reflect.Pointer {
		return nil
	}

	fields := Auto[Struct](field.Type.Elem())

	return lo.Map(fields, func(item Field[Struct], _ int) Field[Struct] {

		return &EmbeddedPtrField[Struct]{
			field: item,
			index: field.Index[0],
		}
	})

}

func (this *EmbeddedPtrField[Struct]) Type() reflect.Type {

	return this.field.Type()
}

func (this *EmbeddedPtrField[Struct]) Address(f reflect.Value) unsafe.Pointer {

	return this.Field(f).Addr().UnsafePointer()

}

func (this *EmbeddedPtrField[Struct]) Field(f reflect.Value) reflect.Value {

	return this.field.Field(f.Field(this.index).Elem())
}

func (this *EmbeddedPtrField[Struct]) Set(c *Struct, source container.Getter, bindable Setter) (ok bool, err error) {

	field := reflect.ValueOf(c).Elem().Field(this.index)

	var target reflect.Value
	var assign bool

	if field.IsNil() {
		target = reflect.New(field.Type().Elem())
		assign = true
	} else {
		target = field
	}

	ptr := this.field.Field(target.Elem()).Addr().Interface()

	if source == nil {
		ok, err = bindable.SetDefault(ptr)
	} else {
		ok, err = bindable.Set(ptr, source)
	}
	if !ok || err != nil {
		return ok, err
	}

	if assign {
		field.Set(target)
	}

	return true, nil
}

func (this *EmbeddedPtrField[Struct]) SetDefault(c *Struct, suffix Setter) (bool, error) {

	return this.Set(c, nil, suffix)

}
