package key

import (
	"github.com/aeralia/http_binder/binder2/parameter"
	"github.com/aeralia/value/container"
)

type Key interface {
	//Option[T]
	//Get(value container.Getter) error
	//TypeFilter(source.Parameter) Parameter

	ForParameter(Type parameter.Parameter) ([]Key, bool)
	//Total() (result uint32)
	//Source() Parameter // ([]Source, bool)
	//Parameter() Parameter
	Get(src container.Getter, suffix []any) (*Result, bool, error)
	//GetKeyValue(con container.Getter, suffix []any) (container.Getter, bool, error)
}
type Result struct {
	Key   []any
	Value container.Getter
}

//
//type OptionReceiver struct {
//	Parameter      Sources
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
//func (this *OptionReceiver) TypedForParameter(Parameter option.Parameter) ([]BinderSource, conversion.GetConvertibles, bool) {
//
//	src, ok := this.Parameter.TypedForParameter(Parameter)
//
//	if !ok {
//		return nil, nil, false
//	}
//
//	return src, this.Conversions, true
//}
//
//type Option[Parameter any] struct {
//	Parameter      BinderSource
//	Conversions conversion.Conversions[Parameter]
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
//	return conversions, this.Parameter()
//
//}
