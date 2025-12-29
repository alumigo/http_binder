package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
)

type Embedded[Struct any] struct {
	ComposeBase

	field reflect.StructField
	index int
}

func NewEmbedded[Struct any](field reflect.StructField) []Field[Struct] {

	if !field.Anonymous {
		return nil // errors2.NewUnsupportedType(option.Field.Type)
	}

	if field.Type.Kind() == reflect.Pointer {
		return nil
	}

	result := &Embedded[Struct]{
		field: field,
		index: field.Index[0],
		//},
	}

	return []Field[Struct]{result}
}

func (this *Embedded[Struct]) WithSchema(setter Setter, keys []key.Key) Field[Struct] {

	self := *this
	self.ComposeBase = NewComposeBase(setter, keys)

	return &self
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

func (this *Embedded[Struct]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	return false, nil
}

func (this *Embedded[Struct]) TypedSet(c *Struct, v container.Getter, suffix []any) (bool, error) {

	return false, nil
}
