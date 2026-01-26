package binder

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type nodeField = node.Field

type Bind interface {
	node.Node
	ComposeBind
}
type StructBind interface {
	node.Node
	ComposeBind
	Field(int) Field
	AddKey(int, []string)
	FieldIndexes() []int
}

type BindT[T any] interface {
	Bind
	SetT(*T, container.Getter) (bool, error)
	ValidateT(*T) error
}

type Field interface {
	node.Field
	ComposeBind

	ValidateReflect(reflect.Value) error
	SetReflect(reflect.Value, container.Getter) (bool, error)
}

type ComposeBind interface {
	//
	AddValidators([]validator.Validator)
	AddConversions([]conversion.Conversion)

	ValidatorLength() int
	ConversionLength() int

	Validate(any) error
	Set(any, container.Getter) (bool, error)

	IsSettable(any) bool
	ApplyOption(...Option) error
	ApplyOptionsRecursively(...Option) error

	AddPreExecution(fn ...OptionExecutionEvent)
	AddPostExecution(fn ...OptionExecutionEvent)

	PreExecute(any any) error
	PostExecute(any any) error
}

type Option = func(Bind /*, *lo.Entry[int, Field]*/) error
type OptionExecutionEvent = func(any) error
