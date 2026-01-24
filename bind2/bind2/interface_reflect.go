package bind2

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
	"github.com/gookit/goutil/arrutil"
)

type InterfaceReflect struct {
	*node.Interface

	validator.Validators
	conversion.Conversions
	ComposeExecution
}

func NewInterfaceReflect(
	n node.Node,
	// options []Option,
) (Bind, bool, error) {

	asserted, ok := n.(*node.Interface)
	if !ok {
		return nil, false, nil
	}

	result := &InterfaceReflect{
		Interface: asserted,
	}

	return result, true, nil
	//return result, true, result.ApplyOption(options)
}

func (this *InterfaceReflect) ApplyOption(options ...Option) error {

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

//func (this *InterfaceReflect) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//
//}

func (this *InterfaceReflect) ApplyOptionsRecursively(options ...Option) error {

	return this.ApplyOption(options...)

}

func (this *InterfaceReflect) AddConversions(conversions []conversion.Conversion) {

	this.Conversions.AddConversions(conversions)
	this.Conversions = slices.Clip(arrutil.Filter(this.Conversions, func(v conversion.Conversion) bool {
		return this.Interface.Implement(reflect.TypeOf(v.Target()))
	}))
}

func (this *InterfaceReflect) Set(rv any, value container.Getter) (bool, error) {

	result, ok, err := this.Convert(value.Get())
	if err != nil {
		return false, err
	}

	if !ok {
		result = value.Get()

		resultType := reflect.TypeOf(result)
		if this.Interface.Implement(resultType) {
			return false, errors.NewType(this.Interface.Type(), resultType, nil)
		}
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	reflect.ValueOf(rv).Elem().Set(reflect.ValueOf(result))

	return true, nil
}

func (this *InterfaceReflect) IsSettable(value any) (ok bool) {

	return reflect.TypeOf(value) == reflect.PointerTo(this.Interface.Type())

}
