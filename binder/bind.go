package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
	"github.com/alumigo/validator"
)

type nodeField = schema.Field

//type validators = validator.ValidatorsAny

// type conversions = conversion.ConversionsAny
type validatorsT[T any] = validator.Validators[T]

//type conversionsT[T any] = conversion.Conversions[any, T]

type Bind interface {
	schema.Schema
	ComposeBind
}
type StructBind interface {
	schema.StructSchema
	ComposeBind

	FieldsBinder(onlyExported bool) []Field
	FieldBinder(int) Field
}

type BindT[T any] interface {
	Bind
	Set(*T, container.GetAny) (bool, error)
	Validate(T) error
}

type Field interface {
	schema.Field
	ComposeBind

	ValidateReflect(reflect.Value) error
	SetReflect(reflect.Value, container.GetAny) (bool, error)
}

type ComposeBind interface {
	AddValidators([]validator.ValidatorAny)
	AddConversions([]conversion.ConversionAny)
	//Conversions() conversion.ListAny

	ValidateAny(any) error
	SetAny(any, container.GetAny) (bool, error)

	IsSettable(any) bool

	//AddPreExecution(fn ...OptionExecutionEvent)
	//AddPostExecution(fn ...OptionExecutionEvent)
	//
	//PreExecute(any any) error
	//PostExecute(any any) error

	Option(...schema.Option) error
	OptionRecursive(...schema.Option) error
}

type OptionExecutionEvent = func(any) error
