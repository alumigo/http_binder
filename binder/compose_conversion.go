package binder

import (
	"slices"

	"github.com/aeralia/conversion/conversion"
)

type ComposeConversion[Type any] struct {
	conversion conversion.Conversions[Type]
}

func (this *ComposeConversion[Type]) ModifyConversion(modifier func([]conversion.Conversion[Type]) []conversion.Conversion[Type]) {

	this.SetConversion(modifier(this.GetConversion()))
}

func (this *ComposeConversion[Type]) ModifyConvertible(modifier func([]conversion.Convertible) []conversion.Convertible) {

	this.SetConvertibles(modifier(this.GetConvertible()))

}

func (this *ComposeConversion[Type]) ModifyConvertibleRecursive(modifier func([]conversion.Convertible) []conversion.Convertible) {

	this.ModifyConvertible(modifier)
}

func (this *ComposeConversion[Type]) GetConvertible() []conversion.Convertible {

	return this.conversion.Convertible()

}

func (this *ComposeConversion[Type]) SetConvertibles(convertibles []conversion.Convertible) {

	this.conversion = slices.Clip((conversion.Conversions[Type]{}).AddConvertibles(convertibles))

}

func (this *ComposeConversion[Field]) SetConvertiblesRecursive(convertibles []conversion.Convertible) {

	this.SetConvertibles(convertibles)

}

func (this *ComposeConversion[Type]) GetConversion() []conversion.Conversion[Type] {

	return this.conversion
}

func (this *ComposeConversion[Type]) SetConversion(convertibles []conversion.Conversion[Type]) {

	this.conversion = slices.Clip(convertibles)

}

func (this *ComposeConversion[Type]) Convert(value any) (result Type, ok bool, err error) {

	return this.conversion.Convert(value)

}
