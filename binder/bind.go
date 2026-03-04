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
	//Field(int) Field
	//SetFieldKey(int, []string)
	//GetFieldKey() [][]string

	FieldsBinder(onlyExported bool) []Field
	FieldBinder(int) Field
	//Fields(onlyExported bool) []Field
	//Fields(onlyExported bool) []lo.Entry[string, Field]
	//FieldIndexes() []int
}

type BindT[T any] interface {
	Bind
	SetT(*T, container.Get) (bool, error)
	ValidateT(T) error
	//Schema() schema.Schema
}

type Field interface {
	node.Field
	ComposeBind

	ValidateReflect(reflect.Value) error
	SetReflect(reflect.Value, container.Get) (bool, error)
}

//type Option = func(bind Bind) error

type ComposeBind interface {
	//
	AddValidators([]validator.Validator)
	AddConversions([]conversion.Conversion)

	//ValidatorLength() int
	//ConversionLength() int

	Validate(any) error
	Set(any, container.Get) (bool, error)

	IsSettable(any) bool

	//OptionRecursive(visitor Option)

	AddPreExecution(fn ...OptionExecutionEvent)
	AddPostExecution(fn ...OptionExecutionEvent)

	//Metadata() *[]any

	PreExecute(any any) error
	PostExecute(any any) error
	//Schema() schema.Schema

	Option(...node.Option) error
	OptionRecursive(...node.Option) error
}

// type Option = func(Bind /*, *lo.Entry[int, Field]*/) error
type OptionExecutionEvent = func(any) error
