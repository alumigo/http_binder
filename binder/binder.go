package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/value/value"
)

type Binder[Container any] interface {
	AddConvertibles([]conversion.Convertible)
	IsReceiving(Type Source) bool
	ForType(Type Source) (Binder[Container], bool)
	Set(container *Container, v value.KeyValueGetter) (bool, error)
	SetOption(options ...Opt)
}

type BinderSource interface {
	IsReceiving(Type Source) bool
	ForType(Type Source) (BinderSource, bool)
	Get(keyValue value.KeyValueGetter, suffix ...string) (value.Getter, error)
}
