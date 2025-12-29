package field

import (
	"reflect"
	"unsafe"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder2/key"
	"github.com/aeralia/value/container"
)

type Direct[Struct any] struct {
	ComposeBase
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

func (this *Direct[Struct]) WithSchema(setter Setter, keys []key.Key) Field[Struct] {

	self := *this
	self.ComposeBase = NewComposeBase(setter, keys)

	return &self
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

func (this *Direct[Struct]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	binderT, ok := c.(*Struct)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	return this.TypedSet(binderT, v, suffix)
}

func (this *Direct[Struct]) TypedSet(c *Struct, v container.Getter, suffix []any) (bool, error) {

	uPtr := reflect.ValueOf(c).Elem().Field(this.index).Addr().Interface()

	result, ok, err := this.key.Get(v, suffix)
	if !ok || err != nil {
		return ok, err
	}

	//_ = uPtr
	ok, err = this.Setter.Set(uPtr, result.Value, suffix)
	if err != nil {
		err = errors.NewWithKey(result.Key, err)
	}
	return ok, err
}
