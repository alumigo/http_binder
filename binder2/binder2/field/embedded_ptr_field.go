package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type EmbeddedPtrField[Struct any] struct {
	ComposeBase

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

func (this *EmbeddedPtrField[Struct]) WithSchema(setter Setter, keys []key.Key) Field[Struct] {

	self := *this
	self.ComposeBase = NewComposeBase(setter, keys)

	return &self
}

func (this *EmbeddedPtrField[Struct]) Type() reflect.Type {

	return this.field.Type()
}

func (this *EmbeddedPtrField[Struct]) Address(f reflect.Value) unsafe.Pointer {

	return this.Field(f).Addr().UnsafePointer()

}

func (this *EmbeddedPtrField[Struct]) Field(f reflect.Value) reflect.Value {

	field := f.Field(this.index)

	return this.field.Field(field.Elem())
}

func (this *EmbeddedPtrField[Struct]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	binderT, ok := c.(*Struct)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	return this.TypedSet(binderT, v, suffix)
}

func (this *EmbeddedPtrField[Struct]) TypedSet(c *Struct, v container.Getter, suffix []any) (bool, error) {

	field := reflect.ValueOf(c).Elem().Field(this.index)

	var target reflect.Value
	var assign bool

	if field.IsNil() {
		target = reflect.New(field.Type().Elem())
		assign = true
	} else {
		target = field
	}

	uPtr := this.field.Field(target.Elem()).Addr().Interface()

	result, ok, err := this.key.Get(v, suffix)
	if !ok || err != nil {
		return ok, err
	}

	ok, err = this.Setter.Set(uPtr, result.Value, suffix)
	if err != nil {
		return false, errors.NewWithKey(result.Key, err)
	}
	if !ok {
		return ok, nil
	}

	if assign {
		field.Set(target)
	}

	return true, nil
}
