package executor

//
//import (
//	"errors"
//
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/http_binder/source"
//	"github.com/aeralia/validator/validator"
//	"github.com/aeralia/value/container"
//)
//
//type Base[Field any] struct {
//	sources     source.Sources
//	conversions conversion.ConversionsT[Field]
//	validators  validator.Validators[Field]
//	defaults    *container.StdValue[Field]
//}
//
//func NewBase[Field any](
//	source source.Sources,
//	conversions conversion.ConversionsT[Field],
//	validators validator.Validators[Field],
//	defaults *container.StdValue[Field],
//) *Base[Field] {
//
//	result := &Base[Field]{
//		sources:     source,
//		conversions: conversions,
//		validators:  validators,
//		defaults:    defaults,
//	}
//
//	return result
//}
//
////func (this *Base[T]) AddConvertibles(convertibles []conversion.Convertible) {
////
////	this.ConversionsT = this.ConversionsT.AddConvertibles(convertibles)
////}
//
//func (this *Base[Field]) ConvertT(data any) (result Field, err error) {
//
//	var ok bool
//	result, ok = data.(Field)
//	if ok {
//		return
//	}
//
//	if len(this.conversions) != 0 {
//
//		result, ok, err = this.conversions.ConvertT(data)
//		if ok || err != nil {
//			return
//		}
//	}
//
//	err = errors.New("VALUE TYPE DOES NOT MATCH AAA")
//	return
//}
//
//func (this *Base[Field]) ValidateT(value Field) (err error) {
//
//	if len(this.validators) != 0 {
//
//		err = this.validators.ValidateT(value)
//		if err != nil {
//			return
//		}
//	}
//
//	return
//
//}
//func (this *Base[Field]) Default() (Field, bool) {
//
//	return this.defaults.TypedGet(), this.defaults.IsSet()
//
//}
