package binder

import "github.com/alumigo/conversion"

type ComposeConversionAny struct {
	Conversion conversion.ConversionsAny
}

func (this ComposeConversionAny) AddConversions(values []conversion.ConversionAny) {

	this.Conversion.AddAny(values)
}
