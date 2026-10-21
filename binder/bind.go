package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
	"github.com/alumigo/validator"
)

type nodeField = schema.Field

type validators = validator.Validators

// type conversions = conversion.ConversionsAny
type validatorsT[T any] = validator.ValidatorsT[T]

//type conversionsT[T any] = conversion.Conversions[any, T]

type Bind interface {
	schema.Node
	ComposeBind
}
type StructBind interface {
	schema.StructNode
	ComposeBind

	FieldsBinder(onlyExported bool) []Field
	FieldBinder(int) Field
}

type BindT[T any] interface {
	Bind
	SetT(*T, container.Get) (bool, error)
	ValidateT(T) error
}

type Field interface {
	schema.Field
	ComposeBind

	ValidateReflect(reflect.Value) error
	SetReflect(reflect.Value, container.Get) (bool, error)
}

type ComposeBind interface {
	AddValidators([]validator.Validator)
	AddConversions([]conversion.ConversionAny)
	//Conversions() conversion.ListAny

	Validate(any) error
	Set(any, container.Get) (bool, error)

	IsSettable(any) bool

	AddPreExecution(fn ...OptionExecutionEvent)
	AddPostExecution(fn ...OptionExecutionEvent)

	PreExecute(any any) error
	PostExecute(any any) error

	Option(...schema.Option) error
	OptionRecursive(...schema.Option) error
}

type OptionExecutionEvent = func(any) error
