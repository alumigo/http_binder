package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/value/container"
)

type Setter func(Binder, container.KeyValueGetter) error

type Binder /*[Container any] */ interface {
	//AppendConvertibles([]conversion.Convertible)
	//IsReceiving(Type source.Source) bool
	//ForType(Type source.Source) ([]Binder /*[Container]*/, bool)
	//Set(container *Container, v container.KeyValueGetter) (bool, error)
	//Set(source BinderSource, v container.KeyValueGetter) (bool, error)
	//SetOption(options ...Opt)
	//CreateSetter([]conversion.Convertible) Setter
	//Initialize()
	Initialize(Type source.Source, convertibles conversion.Convertibles) []Binder
	SetToBinder(b Binder, v container.KeyValueGetter, suffix ...any) error
}

type BinderGet[Field any] /*[Container any] */ interface {
	Binder
	//Get(v container.KeyValueGetter, suffix ...any) (res Field, _ bool, _ error)
	SetTo(res *Field, v container.KeyValueGetter, suffix ...any) (_ bool, _ error)
}
