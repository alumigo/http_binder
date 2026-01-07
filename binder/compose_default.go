package binder

import (
	"github.com/aeralia/value/container"
)

type ComposeDefault[Type any] struct {
	defaults container.TypedGetter[Type]
}

func (this *ComposeDefault[Type]) GetDefault() container.TypedGetter[Type] {

	return this.defaults

}

func (this *ComposeDefault[Type]) ModifyDefault(modifier func(getter container.TypedGetter[Type]) container.TypedGetter[Type]) {

	this.defaults = modifier(this.GetDefault())
}
