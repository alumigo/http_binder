package source

import (
	"github.com/aeralia/conversion/conversion"
)

type OptionReceiver struct {
	Source      BinderSources
	Conversions conversion.Convertibles
}

func NewOptionReceiver(source OptionFn) *OptionReceiver {

	result := &OptionReceiver{}
	source.Apply(result)

	return result
}

func (this *OptionReceiver) AppendConvertibles(cov []conversion.Convertible) {

	this.Conversions = append(this.Conversions, cov...)
}

func (this *OptionReceiver) ForType(Type Source) ([]BinderSource, conversion.Convertibles, bool) {

	src, ok := this.Source.ForType(Type)

	if !ok {
		return nil, nil, false
	}

	return src, this.Conversions, true
}

type Option[Type any] struct {
	Source      BinderSource
	Conversions conversion.Conversions[Type]
}

//func (this *optionFn[Field]) CreateSetter(cov []conversion.Convertible) (conversion.Conversions[Field], source.BinderSource) {
//
//	conversions := conversion.Conversions[Field]{}
//
//	if this.Conversion != nil {
//
//		conversions = append(conversions, this.Conversion()...)
//	}
//
//	conversions = conversions.AppendConvertibles(cov)
//
//	return conversions, this.Source()
//
//}
