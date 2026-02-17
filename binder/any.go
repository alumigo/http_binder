package binder

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	//"github.com/aeralia/value/schema"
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

func (this *Any) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this /*, nil*/)
}

func (this *Any) OptionRecursive(options ...node.Option) error {

	return this.Option(options...)

}

func (this *Any) Validate(target any) error {

	if len(this.validators) == 0 {
		return nil
	}

	rv := reflect.ValueOf(target)
	return this.validators.Validate(rv.Elem().Interface())
}

func (this *Any) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(conversion.FilterType(this.conversions, this.Any.Create()))
}

func (this *Any) SetT(rv *any, value container.Get) (bool, error) {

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

func (this *Any) Set(rv any, value container.Get) (bool, error) {

	return this.SetT(rv.(*any), value)
}

func (this *Any) ConcreteNode() node.Node {

	return this
}

//func (this *Any) Schema() schema.Schema {
//
//	//s := this.Any.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//return s
//
//	return schema.Schema{}
//}
