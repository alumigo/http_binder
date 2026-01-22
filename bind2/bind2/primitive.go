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

func NewPrimitive[T number.Number | bool | string | rune](n node.Node, options []Option) (Bind, bool, error) {

	if reflect.TypeFor[T]() != n.Type() {
		return nil, false, nil
	}

	result := &Primitive[T]{
		Primitive: n.(*node.Primitive[T]),
	}

	return result, true, result.ApplyOption(options)

}

func (this *Primitive[T]) ApplyOption(options []Option) error {

	return Options(options).Apply(this, nil)
}

func (this *Primitive[T]) AddConversionsNested(conversions []conversion.Conversion) {

	this.AddConversions(conversions)
}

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
