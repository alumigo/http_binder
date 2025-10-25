package source

type OptionFn interface {
	Apply(receiver *OptionReceiver)
}

//func (this *optionFn[Field]) AppendConvertibles(cov []conversion.Convertible) {
//
//	this.Conversions = arrutil.CloneSlice(this.Conversions.AppendConvertibles(cov))
//}
//
//func (this *optionFn[Field]) ForType(Type Source) (BinderSource, bool) {
//
//	return this.Source.ForType(Type)
//}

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
