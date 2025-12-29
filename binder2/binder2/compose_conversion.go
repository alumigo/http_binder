package binder2

import (
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
)

type ComposeConversion[Type any /*, Return any*/] struct {
	conversion conversion.Conversions[Type]
	//returns    Return
}

//func (this *ComposeConversion[Type, Return]) Convertible(options ...func(OptionConvertible)) Return {
//
//	for _, option := range options {
//		option(this)
//	}
//	return this.returns
//}

//func (this *ComposeConversion[Type, Return]) Conversion(options ...func(optionConversion OptionConversion[Type])) Return {
//
//	for _, option := range options {
//		option(this)
//	}
//	return this.returns
//}

func (this *ComposeConversion[Type /*, Return*/]) GetConvertibles() conversion.Convertibles {

	return this.conversion.Convertible()

}

func (this *ComposeConversion[Type /*, Return*/]) AddConvertibles(convertibles ...conversion.Convertible) /*Return*/ {

	this.conversion = slices.Clip(this.conversion.AddConvertibles(convertibles))

	//return this.returns
}

func (this *ComposeConversion[Field /*, Return*/]) AddConvertiblesRecursive(convertibles ...conversion.Convertible) /*Return*/ {

	this.AddConvertibles(convertibles...)

	//return this.returns

}

func (this *ComposeConversion[Type /*, Return*/]) GetConversion() conversion.Conversions[Type] {

	return this.conversion
}

func (this *ComposeConversion[Type /*, Return*/]) AddConversion(convertibles ...conversion.Conversion[Type]) /*Return*/ {

	this.conversion = slices.Clip(append(this.conversion, convertibles...))

	//return this.returns

}

func (this *ComposeConversion[Type /*, Return*/]) Convert(value any) (result Type, ok bool, err error) {

	result, ok, err = this.conversion.Convert(value)
	if err != nil {
		return
	}
	if !ok {
		return result, ok, errors.NewTypeFromValue(result, value, nil)
	}

	return
}
