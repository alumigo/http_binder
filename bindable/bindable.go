package bindable

import (
	"github.com/aeralia/http_binder/binder"
)

type Bindable[T any] interface {
	Binder(opts ...binder.Option[T]) binder.BinderT[T]
}
