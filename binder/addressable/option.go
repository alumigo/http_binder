package addressable

import (
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/addressable"
)

type Option interface {
	addressable.Addressable
	Apply(bind node.Node) error
}

type OptionStd[T any] struct {
	addressable.Addressable
	options []node.Option
}

func NewOption[T any](field *T, options ...node.Option) *OptionStd[T] {

	result := &OptionStd[T]{
		Addressable: addressable.NewPointer(field),
		options:     options,
	}

	return result
}

func (this *OptionStd[T]) Apply(n node.Node) error {

	return node.Observers(this.options).Observe(n)
}
