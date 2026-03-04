package binder

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type nodeField = node.Field

type validators = validator.Validators
type conversions = conversion.Conversions
type validatorsT[T any] = validator.ValidatorsT[T]
type conversionsT[T any] = conversion.ConversionsT[T]

type Bind interface {
	node.Node
	ComposeBind
}
type StructBind interface {
	node.StructNode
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
	node.Field
	ComposeBind

	ValidateReflect(reflect.Value) error
	SetReflect(reflect.Value, container.Get) (bool, error)
}

type ComposeBind interface {
	AddValidators([]validator.Validator)
	AddConversions([]conversion.Conversion)

	Validate(any) error
	Set(any, container.Get) (bool, error)

	IsSettable(any) bool

	AddPreExecution(fn ...OptionExecutionEvent)
	AddPostExecution(fn ...OptionExecutionEvent)

	PreExecute(any any) error
	PostExecute(any any) error

	Option(...node.Option) error
	OptionRecursive(...node.Option) error
}

type OptionExecutionEvent = func(any) error
