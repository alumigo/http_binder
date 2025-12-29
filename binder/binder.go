package binder

import (
	option2 "github.com/aeralia/http_binder/option"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/value/container"
)

//type Option[Field any] func(BinderOption[Field])

//type Setter func(Binder, container.KeyValueGetter) error

type Binder interface {
	Build(source source.Source, option func(baseOption option2.BaseOption))
	//AddConvertibles([]conversion.Convertible)
	//IsReceiving(Type source.Type) bool
	//TypedForParameter(Type source.Type) ([]Binder /*[Container]*/, bool)
	//Set(container *Container, v container.KeyValueGetter) (bool, error)
	//Set(source BinderSource, v container.KeyValueGetter) (bool, error)
	//SetOption(options ...Opt)
	//CreateSetter([]conversion.Convertible) Setter
	//Initialize()
	//Initialize(Type processor.Type, convertibles conversion.GetConvertibles) []Binder
	//SetToBinder(b Binder, v container.KeyValueGetter, suffix ...any) error
	//TypedForParameter(src source.Type) Binder[Container]
	//AddSource(source ...source.Source) Binder[Container]
	//AddConvertible(source ...conversion.Convertible) Binder[Container]
	//Set(c *Container, v container.Getter, suffix ...any) (ok bool, err error)

	//FilterAddress(unsafe.Pointer) (Binder, bool)
	//GetValue(v container.Getter, suffix ...any) (data container.Getter, ok bool, err error)

	//Get() any
	//Build(src source.Source) (result []executor.Executor)
}

type BinderT[T any] interface {
	//AddConvertibles([]conversion.Convertible)
	//IsReceiving(Type source.Type) bool
	//TypedForParameter(Type source.Type) ([]Binder /*[Container]*/, bool)
	//Set(container *Container, v container.KeyValueGetter) (bool, error)
	//Set(source BinderSource, v container.KeyValueGetter) (bool, error)
	//SetOption(options ...Opt)
	//CreateSetter([]conversion.Convertible) Setter
	//Initialize()
	//Initialize(Type processor.Type, convertibles conversion.Convertibles) []Binder
	//SetToBinder(b Binder, v container.KeyValueGetter, suffix ...any) error
	//TypedForParameter(src source.Type) Binder[Container]
	//AddSource(source ...source.Source) Binder[Container]
	//AddConvertible(source ...conversion.Convertible) Binder[Container]
	//Set(c *Container, v container.Getter, suffix ...any) (ok bool, err error)
	Get() *T
	//GetValue(v container.Getter, suffix ...any) (data container.Getter, ok bool, err error)

	//Get() any
	//Build(src source.Source) (result []executor.Executor)
}

type Executor interface {
	Set(c Binder, v container.Getter, suffix []any) (bool, error)
}

type BinderOption[T any, Container any] /*[Container any] */ interface {
	//Binder[Container]
	//AddConvertibles([]conversion.Convertible)
	//IsReceiving(Type source.Type) bool
	//TypedForParameter(Type source.Type) ([]Binder /*[Container]*/, bool)
	//Set(container *Container, v container.KeyValueGetter) (bool, error)
	//Set(source BinderSource, v container.KeyValueGetter) (bool, error)
	//SetOption(options ...Opt)
	//CreateSetter([]conversion.Convertible) Setter
	//Initialize()
	//Initialize(Type processor.Type, convertibles conversion.GetConvertibles) []Binder
	//SetToBinder(b Binder, v container.KeyValueGetter, suffix ...any) error
	//AddConversion(conversion ...conversion.GetConversion[T]) BinderOption[T, Container]
	//AddOption(opts ...Option[Field]) Binder[Container]
	//SetDefaults(def T) BinderOption[T, Container]
	//SetValidators(validators ...validator.Validator[T]) BinderOption[T, Container]
	//GetValidators() validator.GetValidators[T]
	//
	//Convert(data any) (result T, err error)
	//Validate(value T) (err error)
	//Default() (T, bool)
	//SetField(c *T, v container.Getter, defaults bool, suffix ...any) (ok bool, err error)
	//Get(v container.Getter, defaults bool, suffix ...any) (T, bool, error)
	//Get() any
	//Build(src source.Source) (result []executor.Executor)
}

//type BinderGet[Field any] /*[Container any] */ interface {
//	Binder
//	//Get(v container.KeyValueGetter, suffix ...any) (res Field, _ bool, _ error)
//	//SetTo(res *Field, v container.KeyValueGetter, suffix ...any) (_ bool, _ error)
//}
