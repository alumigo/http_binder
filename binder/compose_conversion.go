package binder

import (
	"slices"

	"github.com/aeralia/conversion/conversion"
)

type ComposeConversion[Type any] struct {
	conversion conversion.ConversionsT[Type]
}

func (this *ComposeConversion[Type]) ModifyConversion(modifier func([]conversion.ConversionT[Type]) []conversion.ConversionT[Type]) {

	this.SetConversion(modifier(this.GetConversion()))
}

func (this *ComposeConversion[Type]) ModifyConvertible(modifier func([]conversion.Conversion) []conversion.Conversion) {

	this.SetConvertibles(modifier(this.GetConvertible()))

}

func (this *ComposeConversion[Type]) ModifyConvertibleRecursive(modifier func([]conversion.Conversion) []conversion.Conversion) {

	this.ModifyConvertible(modifier)
}

func (this *ComposeConversion[Type]) GetConvertible() []conversion.Conversion {

	return this.conversion.Conversions()

}

func (this *ComposeConversion[Type]) SetConvertibles(convertibles []conversion.Conversion) {

	this.conversion = slices.Clip((conversion.ConversionsT[Type]{}).AddConvertibles(convertibles))

}

func (this *ComposeConversion[Field]) SetConvertiblesRecursive(convertibles []conversion.Conversion) {

	this.SetConvertibles(convertibles)

}

func (this *ComposeConversion[Type]) GetConversion() []conversion.ConversionT[Type] {

	return this.conversion
}

func (this *ComposeConversion[Type]) SetConversion(convertibles []conversion.ConversionT[Type]) {

	this.conversion = slices.Clip(convertibles)

}

func (this *ComposeConversion[Type]) Convert(value any) (result Type, ok bool, err error) {

	return this.conversion.ConvertT(value)

}
