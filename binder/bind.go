package binder

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/aeralia/value/schema"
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
	SetT(*T, container.Get) (bool, error)
	ValidateT(*T) error
	Schema() schema.Schema
}

type Field interface {
	node.Field
	ComposeBind

	ValidateReflect(reflect.Value) error
	SetReflect(reflect.Value, container.Get) (bool, error)
}

type ComposeBind interface {
	//
	AddValidators([]validator.Validator)
	AddConversions([]conversion.Conversion)

	ValidatorLength() int
	ConversionLength() int

	Validate(any) error
	Set(any, container.Get) (bool, error)

	IsSettable(any) bool
	ApplyOption(...Option) error
	ApplyOptionsRecursively(...Option) error

	AddPreExecution(fn ...OptionExecutionEvent)
	AddPostExecution(fn ...OptionExecutionEvent)

	Metadata() *[]any

	PreExecute(any any) error
	PostExecute(any any) error
	Schema() schema.Schema
}

type Option = func(Bind /*, *lo.Entry[int, Field]*/) error
type OptionExecutionEvent = func(any) error
