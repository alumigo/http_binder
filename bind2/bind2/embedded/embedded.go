package embedded

import (
	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/samber/lo"
)

type Addressable interface {
	Address() string
	Apply(bind2.Bind, *lo.Entry[int, bind2.Field]) error
}

type OptionFn[T any] = func(bind2.Bind, *lo.Entry[int, bind2.Field]) error

type Embedded interface {
	EmbeddedOption() []Addressable
}
