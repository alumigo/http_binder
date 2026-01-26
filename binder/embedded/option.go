package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/reflection/node"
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

func (this *Option[T]) Apply(bind binder.Bind /*field *lo.Entry[int, binder.Field]*/) error {

	//if field != nil {
	//
	//	return field.Value.ApplyOption(this.options...)
	//
	//}

	return bind.ApplyOption(this.options...)

}
