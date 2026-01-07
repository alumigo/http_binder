package binder

import (
	"reflect"
	"unsafe"
)

type Field[F any] struct {
	binder  BinderT[F]
	address unsafe.Pointer
}

func NewField[F any](
	field *F,
	binder BinderT[F],
) *Field[F] {

	result := &Field[F]{
		address: unsafe.Pointer(field),
		binder:  binder,
	}

	return result
}

func NewFieldPrimitive[F PrimitiveType](
	field *F,
	opts ...Option[F],
) *Field[F] {

	return NewField[F](field, NewPrimitive[F](opts...))
}

func (this *Field[T]) Binder() Binder {

	return this.binder
}

func (this *Field[T]) Address() unsafe.Pointer {

	return this.address
}

func (this *Field[T]) Type() reflect.Type {

	var t T
	return reflect.TypeOf(t)
}
