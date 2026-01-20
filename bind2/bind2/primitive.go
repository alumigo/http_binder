package bind2

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/number/number"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Primitive[T number.Number | bool | string | rune] struct {
	*node.Primitive[T]

	validator.ValidatorsT[T]
	conversion.ConversionsT[T]
}

func NewPrimitive[T number.Number | bool | string | rune](n node.Node, tags []string) (Bind, bool, error) {

	if reflect.TypeFor[T]() != n.Type() {
		return nil, false, nil
	}

	return &Primitive[T]{
		Primitive: n.(*node.Primitive[T]),
	}, true, nil

	//
	//switch asserted := n.(type) {
	//case *node.Primitive[bool]:
	//	return &Primitive[T]{Primitive: asserted}, true, nil
	//case *node.Primitive[int]:
	//	return &Primitive[int]{Primitive: asserted}, true, nil
	//case *node.Primitive[int8]:
	//	return &Primitive[int8]{Primitive: asserted}, true, nil
	//case *node.Primitive[int16]:
	//	return &Primitive[int16]{Primitive: asserted}, true, nil
	//case *node.Primitive[int32]:
	//	return &Primitive[int32]{Primitive: asserted}, true, nil
	//case *node.Primitive[int64]:
	//	return &Primitive[int64]{Primitive: asserted}, true, nil
	//case *node.Primitive[uint]:
	//	return &Primitive[uint]{Primitive: asserted}, true, nil
	//case *node.Primitive[uint8]:
	//	return &Primitive[uint8]{Primitive: asserted}, true, nil
	//case *node.Primitive[uint16]:
	//	return &Primitive[uint16]{Primitive: asserted}, true, nil
	//case *node.Primitive[uint32]:
	//	return &Primitive[uint32]{Primitive: asserted}, true, nil
	//case *node.Primitive[uint64]:
	//	return &Primitive[uint64]{Primitive: asserted}, true, nil
	//case *node.Primitive[float32]:
	//	return &Primitive[float32]{Primitive: asserted}, true, nil
	//case *node.Primitive[float64]:
	//	return &Primitive[float64]{Primitive: asserted}, true, nil
	//case *node.Primitive[string]:
	//	return &Primitive[string]{Primitive: asserted}, true, nil
	//
	//default:
	//	return nil, false, nil
	//}

}

func (this *Primitive[T]) AddConversionsNested(conversions []conversion.Conversion) {

	this.AddConversions(conversions)
}

//func (this *Primitive[T]) SetReflect(rv reflect.Value, value container.Getter) (bool, error) {
//
//	return this.Set(rv.Interface(), value)
//}

func (this *Primitive[T]) SetT(rv *T, value container.Getter) (bool, error) {

	result, ok, err := this.ConvertT(value.Get())
	if err != nil {
		return false, err
	}

	if ok {
		*rv = result

		err = this.ValidateT(result)
		if err != nil {
			return false, err
		}

		return true, nil

	}

	err = this.ValidateT(result)
	if err != nil {
		return false, err
	}

	return false, nil
}

func (this *Primitive[T]) Set(rv any, value container.Getter) (bool, error) {

	return this.SetT(rv.(*T), value)
}

func (this *Primitive[T]) IsSettable(value any) (ok bool) {

	_, ok = value.(*T)
	return ok
}
