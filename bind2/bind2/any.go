package bind2

import (
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Any struct {
	*node.Any

	validator.Validators
	conversion.Conversions
	ComposeIsSettableType[any]
	ComposeExecution
}

func NewAny(n node.Node /*, options []Option*/) (Bind, bool, error) {

	asserted, ok := n.(*node.Any)
	if !ok {
		return nil, false, nil
	}

	result := &Any{
		Any: asserted,
	}

	return result, true, nil
	//return result, true, result.ApplyOption(options)

}

func (this *Any) ApplyOptionsRecursively(options ...Option) error {

	return this.ApplyOption(options...)

}

func (this *Any) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

func (this *Any) AddConversions(conversions []conversion.Conversion) {

	this.Conversions.AddConversions(conversions)
	this.Conversions = slices.Clip(conversion.FilterType(this.Conversions, this.Any.Create()))
}

//func (this *Any) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//}

func (this *Any) SetT(rv *any, value container.Getter) (bool, error) {

	result := value.Get()

	converted, ok, err := this.Convert(result)
	if err != nil {
		return false, err
	}
	if ok {
		result = converted
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	*rv = result
	return true, nil

}

func (this *Any) Set(rv any, value container.Getter) (bool, error) {

	return this.SetT(rv.(*any), value)
}

//func (this *Any) IsSettable(value any) (ok bool) {
//
//	_, ok = value.(*any)
//	return ok
//}
