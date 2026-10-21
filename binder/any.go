package binder

import (
	"slices"

	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema"
)

type Any struct {
	*schema.Any

	validators

	conversions conversion.ConversionsAny
	//conversions
	ComposeConversionAny
	ComposeIsSettableType[any]
	ComposeExecution
}

func NewAny(n schema.Node) (Bind, bool, error) {

	asserted, ok := n.(*schema.Any)
	if !ok {
		return nil, false, nil
	}

	result := &Any{
		Any: asserted,
	}

	return result, true, nil

}

func (this *Any) Option(options ...schema.Option) error {

	return schema.Observers(options).Observe(this /*, nil*/)
}

func (this *Any) OptionRecursive(options ...schema.Option) error {

	return this.Option(options...)

}

func (this *Any) ValidateAny(target any) error {

	if len(this.validators) == 0 {
		return nil
	}

	return this.validators.Validate(target)
}

func (this *Any) AddConversions(conversions []conversion.ConversionAny) {

	this.conversions.AddAny(conversions)
	this.conversions = slices.Clip(conversion.FilterResult(this.conversions, this.Any.Create()))
}

func (this *Any) SetT(rv *any, value container.GetAny) (bool, error) {

	result := value.GetAny()

	converted, ok, err := this.Conversion.ConvertAny(result)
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

func (this *Any) Set(rv any, value container.GetAny) (bool, error) {

	return this.SetT(rv.(*any), value)
}

func (this *Any) ConcreteNode() schema.Node {

	return this
}
