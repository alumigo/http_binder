package embedded

import (
	"github.com/aeralia/http_binder/binder"
)

type Addressable interface {
	Address() string
	Apply(binder.Bind /*, *lo.Entry[int, binder.Field]*/) error
}

type OptionFn[T any] = func(binder.Bind /*, *lo.Entry[int, binder.Field]*/) error

type Embedded interface {
	EmbeddedOption() []Addressable
}

type Resolver func(any) ([]Addressable, bool)

type BinderValidator interface {
	EmbeddedValidator() []Addressable
}
