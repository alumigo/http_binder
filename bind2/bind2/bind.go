package bind2

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type nodeField = node.Field

type Bind interface {
	node.Node
	ComposeBind

	//SetIterator(reflect.Value, container.Getter) (bool, error)

}
type StructBind interface {
	node.Node
	ComposeBind

	AddKey(int, []string)
	//Tags() map[string]int

	//SetIterator(reflect.Value, container.Getter) (bool, error)

}

type BindT[T any] interface {
	Bind
	SetT(*T, container.Getter) (bool, error)
}

type Field interface {
	node.Field
	ComposeBind

	SetReflect(rv reflect.Value, value container.Getter) (ok bool, err error)
}

type ComposeBind interface {
	AddValidators([]validator.Validator)
	AddConversions([]conversion.Conversion)
	//AddConversionsNested([]conversion.Conversion)

	Set(any, container.Getter) (bool, error)
	IsSettable(any) bool
	ApplyOption(...Option) error
	ApplyOptionsRecursively(...Option) error

	AddPreExecution(fn ...OptionExecutionEvent)
	AddPostExecution(fn ...OptionExecutionEvent)

	PreExecute(any any) error
	PostExecute(any any) error
}

type Option = func(Bind, *lo.Entry[int, Field]) error
type OptionExecutionEvent = func(any) error
