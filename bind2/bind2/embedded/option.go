package embedded

import (
	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/aeralia/reflection/node"
	"github.com/samber/lo"
)

type Option[T any] struct {
	address string
	options []OptionFn[T]
}

func NewOption[T any](field *T, options ...OptionFn[T]) *Option[T] {

	result := &Option[T]{
		options: options,
	}

	addr, ok := node.NewAddressFromPointer(field)
	if ok {
		result.address = addr.Identifier()
	}

	return result
}

func (this *Option[T]) Address() string {

	return this.address
}

func (this *Option[T]) Apply(bind bind2.Bind, field *lo.Entry[int, bind2.Field]) error {

	if field != nil {

		return field.Value.ApplyOption(this.options...)

	}

	return bind.ApplyOption(this.options...)

}
