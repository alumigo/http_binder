package binder

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/errors"
	"github.com/alumigo/schema"
	"github.com/alumigo/types"
)

type Primitive[T types.Primitive] struct {
	*schema.Primitive[T]

	//validatorsT[T]
	//conversionsT[T]
	ComposeConversion[T]
	ComposeValidator[T]

	ComposeIsSettableType[T]
	ComposeExecution
}

func NewPrimitive[T types.Primitive](n schema.Schema /*, options []Option*/) (Bind, bool, error) {

	if reflect.TypeFor[T]() != n.Type() {
		return nil, false, nil
	}

	result := &Primitive[T]{
		Primitive: n.(*schema.Primitive[T]),
	}

	return result, true, nil

}

func (this *Primitive[T]) AddConversions(values []conversion.ConversionAny) {

	_, ok := any(*new(T)).(int)

	this.Conversion.AddAny(values)

	_ = ok
	return
}

func (this *Primitive[T]) Option(options ...schema.Option) error {

	return schema.Observers(options).Observe(this)
}

func (this *Primitive[T]) OptionRecursive(options ...schema.Option) error {

	return this.Option(options...)
}

func (this *Primitive[T]) Set(rv *T, value container.GetAny) (bool, error) {

	raw := value.GetAny()
	result, ok, err := this.Conversion.Convert(raw)
	if err != nil {
		return false, err
	}

	if !ok {
		var zero T
		return false, errors.NewTypeFromValue(zero, raw)
	}

	*rv = result

	err = this.Validator.Validate(result)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (this *Primitive[T]) SetAny(rv any, value container.GetAny) (bool, error) {

	return this.Set(rv.(*T), value)
}

func (this *Primitive[T]) ConcreteNode() schema.Schema {

	return this
}
