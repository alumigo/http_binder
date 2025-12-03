package factory

import (
	"github.com/aeralia/http_binder/binder"
)

type Binder[Type binder.Bindable[T], T any] struct {
	Factory func() Type
}

func NewBinder[Type binder.Bindable[T], T any](
	fn func() Type,
) *Binder[Type, T] {
	result := &Binder[Type, T]{
		Factory: fn,
	}

	return result

}

func (b *Binder[Type, T]) New() Type {

	return b.Factory()
}
