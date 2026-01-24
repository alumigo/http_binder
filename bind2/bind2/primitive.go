package bind2

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/number/number"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Primitive[T number.Number | bool | string | rune] struct {
	*node.Primitive[T]

	validator.ValidatorsT[T]
	conversion.ConversionsT[T]
	ComposeIsSettableType[T]
	ComposeExecution
}

func NewPrimitive[T number.Number | bool | string | rune](n node.Node /*, options []Option*/) (Bind, bool, error) {

	if reflect.TypeFor[T]() != n.Type() {
		return nil, false, nil
	}

	result := &Primitive[T]{
		Primitive: n.(*node.Primitive[T]),
	}

	//return result, true, result.ApplyOption(options)
	return result, true, nil

}

func (this *Primitive[T]) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

func (this *Primitive[T]) ApplyOptionsRecursively(options ...Option) error {

	return this.ApplyOption(options...)
	//if err != nil {
	//	return err
	//}
	//
	//return this.item.ApplyOptionsRecursively(options)
}

//func (this *Primitive[T]) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//}

func (this *Primitive[T]) SetT(rv *T, value container.Getter) (bool, error) {

	raw := value.Get()
	result, ok, err := this.ConvertT(raw)
	if err != nil {
		return false, err
	}

	if !ok {
		var zero T
		return false, errors.NewTypeFromValue(zero, raw, nil)
	}

	*rv = result

	err = this.ValidateT(result)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (this *Primitive[T]) Set(rv any, value container.Getter) (bool, error) {

	return this.SetT(rv.(*T), value)
}

//func (this *Primitive[T]) IsSettable(value any) (ok bool) {
//
//	_, ok = value.(*T)
//	return ok
//}
