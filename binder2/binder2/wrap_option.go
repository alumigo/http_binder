package binder2

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/http_binder/binder2/key"
//	"github.com/aeralia/validator/validator"
//)
//
//type WrapOption[Type any] struct {
//	OptionT[Type]
//}
//
//func (this *WrapOption[Type]) GetConvertibles(convertibles ...conversion.Convertible) OptionT[Type] {
//
//	this.OptionT.GetConvertibles(convertibles...)
//	return this.OptionT
//
//}
//func (this *WrapOption[Type]) GetValidators(validator ...validator.Validator[Type]) OptionT[Type] {
//
//	this.OptionT.GetValidators(validator...)
//	return this.OptionT
//
//}
//
//func (this *WrapOption[Type]) GetConversion(convertibles ...conversion.GetConversion[Type]) OptionT[Type] {
//
//	this.OptionT.GetConversion(convertibles...)
//	return this.OptionT
//
//}
//func (this *WrapOption[Type]) GetKey(keys ...key.GetKey) OptionT[Type] {
//
//	this.OptionT.GetKey(keys...)
//	return this.OptionT
//}
