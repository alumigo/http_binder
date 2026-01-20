package bind2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Bind interface {
	node.Node
	Set(any, container.Getter) (bool, error)
	IsSettable(any) bool
	//SetReflect(reflect.Value, container.Getter) (bool, error)
	AddValidators([]validator.Validator)
	AddConversions([]conversion.Conversion)
	AddConversionsNested([]conversion.Conversion)
}

type BindT[T any] interface {
	Bind
	SetT(*T, container.Getter) (bool, error)
}
