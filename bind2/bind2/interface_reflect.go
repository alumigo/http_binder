package bind2

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type InterfaceReflect struct {
	*node.Interface

	validator.Validators
	conversion.Conversions
}

func NewInterfaceReflect(
	n node.Node,
	options []Option,
) (Bind, bool, error) {

	asserted, ok := n.(*node.Interface)
	if !ok {
		return nil, false, nil
	}

	result := &InterfaceReflect{
		Interface: asserted,
	}

	return result, true, result.ApplyOption(options)
}

func (this *InterfaceReflect) ApplyOption(options []Option) error {

	return Options(options).Apply(this, nil)
}

// func (this *InterfaceReflect) AddValidators(conversions []conversion.Conversion) {
//
//		conv := conversion.ConversionsT{}
//		conv.AddConversions(this.InterfaceReflectReflect.Conversions)
//		conv.AddConversions(conversions)
//		this.InterfaceReflectReflect.Conversions = conv.Conversions()
//
//		for _, nodeField := range this.fields {
//			nodeField.AddConversionsNested(conversions)
//		}
//	}

func (this *InterfaceReflect) AddConversionsNested(conversions []conversion.Conversion) {

	this.Conversions = slices.Clip(conversion.FilterType(this.Conversions, this.Create()))

}

//func (this *InterfaceReflect) IsSettable(value any) bool {
//
//	return PointerTo(this.Type(), value)
//
//}

func (this *InterfaceReflect) Set(rv any, value container.Getter) (bool, error) {

	result, ok, err := this.Convert(value.Get())
	if err != nil {
		return false, err
	}

	if !ok {
		result = value.Get()

		resultType := reflect.TypeOf(result)
		if this.Interface.Type().Implements(resultType) {
			return false, errors.NewType(this.Interface.Type(), resultType, nil)
		}
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	reflect.ValueOf(rv).Set(reflect.ValueOf(result))

	return true, nil
}

func (this *InterfaceReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Interface.Type())

}
