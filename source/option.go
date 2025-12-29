package source

import (
	"github.com/aeralia/value/container"
)

type Source interface {
	//Option[T]
	//Get(value container.Getter) error
	//TypeFilter(source.Type) Type

	ForType(Type Type) ([]Source, bool)
	//Total() (result uint32)
	//Source() Type // ([]Source, bool)
	//Type() Type
	Get(src container.Getter, suffix []any) (container.Getter, bool, error)
}

//
//type OptionReceiver struct {
//	Type      Sources
//	Conversions conversion.GetConvertibles
//}
//
//func NewOptionReceiver(source OptionFn) *OptionReceiver {
//
//	result := &OptionReceiver{}
//	source.Apply(result)
//
//	return result
//}
//
//func (this *OptionReceiver) AddConvertibles(cov []conversion.Convertible) {
//
//	this.Conversions = append(this.Conversions, cov...)
//}
//
//func (this *OptionReceiver) TypedForParameter(Type option.Type) ([]BinderSource, conversion.GetConvertibles, bool) {
//
//	src, ok := this.Type.TypedForParameter(Type)
//
//	if !ok {
//		return nil, nil, false
//	}
//
//	return src, this.Conversions, true
//}
//
//type Option[Type any] struct {
//	Type      BinderSource
//	Conversions conversion.Conversions[Type]
//}

//func (this *optionFn[Field]) CreateSetter(cov []conversion.Convertible) (conversion.Conversions[Field], source.BinderSource) {
//
//	conversions := conversion.Conversions[Field]{}
//
//	if this.GetConversion != nil {
//
//		conversions = append(conversions, this.GetConversion()...)
//	}
//
//	conversions = conversions.AddConvertibles(cov)
//
//	return conversions, this.Type()
//
//}
