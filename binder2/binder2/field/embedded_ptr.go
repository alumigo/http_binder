package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
)

type EmbeddedPtr[Struct any] struct {
	ComposeBase

	field Field[Struct]
}

func NewEmbeddedPtr[Struct any](field reflect.StructField) []Field[Struct] {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() != reflect.Pointer {
		return nil
	}

	result := &EmbeddedPtr[Struct]{
		field: &Embedded[Struct]{
			field: field,
			index: field.Index[0],
		},
	}

	return []Field[Struct]{result}
}

func (this *EmbeddedPtr[Struct]) WithSchema(setter Setter, keys []key.Key) Field[Struct] {

	self := *this
	self.ComposeBase = NewComposeBase(setter, keys)

	return &self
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

func (this *EmbeddedPtr[Struct]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	return false, nil
}

func (this *EmbeddedPtr[Struct]) TypedSet(c *Struct, v container.Getter, suffix []any) (bool, error) {

	return false, nil
}
