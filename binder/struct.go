package binder

import (
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

type Struct[T any] struct {
	*StructReflect
}

func NewStruct[T any](
	n node.Node,
) (Bind, bool, error) {

	str, ok, err := NewStructReflect(n)
	if !ok || err != nil {
		return nil, ok, err
	}

	if reflect.TypeFor[T]() != str.Type() {
		return nil, false, err
	}

	result := &Struct[T]{
		StructReflect: str.(*StructReflect),
	}

	return result, true, nil
}

func (this *Struct[T]) SetT(target *T, value container.Getter) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}
