package source

//type OptionFn interface {
//	Apply(receiver *OptionReceiver)
//}

//func (this *optionFn[Field]) AddConvertibles(cov []conversion.Convertible) {
//
//	this.Conversions = arrutil.CloneSlice(this.Conversions.AddConvertibles(cov))
//}
//
//func (this *optionFn[Field]) TypedForParameter(Type Type) (BinderSource, bool) {
//
//	return this.Type.TypedForParameter(Type)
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
