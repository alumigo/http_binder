package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

//var _ = func(AssignStructFields) any { return nil }(&EmbeddedField{})

type EmbeddedField[Struct any] struct {
	ComposeBase
	field Field[Struct]
	index int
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
			field: item,
			index: field.Index[0],
		}
	})

}
func (this *EmbeddedField[Struct]) WithSchema(setter Setter, keys []key.Key) Field[Struct] {

	self := *this
	self.ComposeBase = NewComposeBase(setter, keys)

	return &self
}

func (this *EmbeddedField[Struct]) Type() reflect.Type {

	return this.field.Type()
}

func (this *EmbeddedField[Struct]) Address(f reflect.Value) unsafe.Pointer {

	return this.Field(f).Addr().UnsafePointer()
}

func (this *EmbeddedField[Struct]) Field(f reflect.Value) reflect.Value {

	ff := f.Field(this.index)
	return this.field.Field(ff)
}

func (this *EmbeddedField[Struct]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	binderT, ok := c.(*Struct)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	return this.TypedSet(binderT, v, suffix)
}

func (this *EmbeddedField[Struct]) TypedSet(c *Struct, v container.Getter, suffix []any) (bool, error) {

	//ff := reflect.ValueOf(c).Elem().Field(this.index)
	uPtr := this.Field(reflect.ValueOf(c).Elem()).Addr().Interface()

	result, ok, err := this.key.Get(v, suffix)
	if !ok || err != nil {
		return ok, err
	}

	//_ = uPtr
	ok, err = this.Setter.Set(uPtr, result.Value, suffix)
	if err != nil {
		return false, errors.NewWithKey(result.Key, err)
	}

	return ok, nil
}
