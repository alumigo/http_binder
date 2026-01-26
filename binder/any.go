package binder

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

type Any struct {
	*node.Any

	ComposeBase
	ComposeIsSettableType[any]
	ComposeExecution
}

func NewAny(n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Any)
	if !ok {
		return nil, false, nil
	}

	result := &Any{
		Any: asserted,
	}

	return result, true, nil

}

func (this *Any) ApplyOptionsRecursively(options ...Option) error {

	return this.ApplyOption(options...)

}

func (this *Any) Validate(target any) error {

	if len(this.validators) == 0 {
		return nil
	}

	rv := reflect.ValueOf(target)
	return this.validators.Validate(rv.Elem().Interface())
}

func (this *Any) ApplyOption(options ...Option) error {

	return Options(options).Apply(this /*, nil*/)
}

func (this *Any) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(conversion.FilterType(this.conversions, this.Any.Create()))
}

func (this *Any) SetT(rv *any, value container.Getter) (bool, error) {

	result := value.Get()

	converted, ok, err := this.conversions.Convert(result)
	if err != nil {
		return false, err
	}
	if ok {
		result = converted
	}

	err = this.validators.Validate(result)
	if err != nil {
		return false, err
	}

	*rv = result
	return true, nil

}

func (this *Any) Set(rv any, value container.Getter) (bool, error) {

	return this.SetT(rv.(*any), value)
}
