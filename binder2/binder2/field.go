package binder2

import (
	"unsafe"

	"github.com/aeralia/http_binder/binder2/key"
)

type FieldImpl[F any] struct {
	//field *F
	schema Schema[F]
	//param   parameter.Parameter
	address unsafe.Pointer

	*ComposeKey /*[*FieldImpl[F]]*/
	//key     key.Keys

	//optionFn  func(option option.Option[F])
	//processor option.Processor[F]
}

func Field[F any](
	field *F,
	schema Schema[F],
	//opts ...func(*FieldImpl[F]),
	keys ...key.Key,
) *FieldImpl[F] {

	result := &FieldImpl[F]{
		address: unsafe.Pointer(field),
		schema:  schema,
		//param:   parameter.Parameter(strconv.FormatUint(uint64(uintptr(unsafe.Pointer(field))), 10)),
	}

	result.ComposeKey = &ComposeKey /*[*FieldImpl[F]]*/ {
		//returns: result,
	}
	result.AddKey(keys...)

	return result
}

//func (this *FieldImpl[Type]) AddKey(keys []key.Key) /*Return*/ {
//
//	this.key = slices.Clip(append(this.key, keys...))
//	//return this.returns
//}
//
//func (this *FieldImpl[Type]) Key() []key.Key {
//
//	return this.key
//}

//func (this *FieldImpl[T]) Schema(options ...Option) {
//
//	this.Setter.Option(options...)
//}

//func (this *FieldImpl[T]) TypedForParameter(param parameter.Parameter) (Schema[T], bool) {
//
//	if this.param == param {
//
//		return this.Schema, true
//	}
//
//	return nil, false
//}

func (this *FieldImpl[T]) Schema() Setter {

	return this.schema
}

func (this *FieldImpl[T]) Address() unsafe.Pointer {

	return this.address
}

//
//func (this *FieldImpl[T, Struct]) FilterAddress(address unsafe.Pointer) (Setter, bool) {
//
//	if unsafe.Pointer(this.field) == address {
//
//		return this, true
//	}
//
//	return nil, false
//}
//
//func (this *FieldImpl[T, Struct]) Init(c *Struct) (bool, error) {
//
//	return this.InitReflectValue(reflect.ValueOf(c))
//
//}
//
//func (this *FieldImpl[T, Struct]) InitReflectValue(c reflect.Value) (bool, error) {
//
//	if c.Kind() == reflect.Pointer {
//		return this.InitReflectValue(c.Elem())
//	}
//
//	ptr := unsafe.Pointer(this.field)
//	_ = ptr
//
//	for i := 0; i < c.NumField(); i++ {
//		field := c.FieldImpl(i)
//		address := field.Addr().UnsafePointer()
//
//		if address == ptr {
//			return true, nil
//		}
//	}
//
//	return true, nil
//
//}
//
//func (this *FieldImpl[T, Struct]) Set(c any, v container.Getter, suffix []any) (bool, error) {
//
//	return true, nil
//}
