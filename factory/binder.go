package factory

import (
	"github.com/aeralia/http_binder/binder"
)

type Binder[Type binder.Bindable[Type]] struct {
	Factory func() Type
}

func NewBinder[Type binder.Bindable[Type]](
	fn func() Type,
) *Binder[Type] {
	result := &Binder[Type]{
		Factory: fn,
	}

	return result

}

func (b *Binder[Type]) New() Type {

	return b.Factory()
}
