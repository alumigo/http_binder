package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/validator/validator"
//)
//
//type ComposeBaseT[T any] struct {
//	validators  validator.ValidatorsT[T]
//	conversions conversion.ConversionsT[T]
//}
//
//func (this *ComposeBaseT[T]) AddConversions(conversions []conversion.Conversion) {
//
//	this.conversions.AddConversions(conversions)
//}
//
//func (this *ComposeBaseT[T]) AddValidators(validators []validator.Validator) {
//
//	this.validators.AddValidators(validators)
//}
//
//func (this *ComposeBaseT[T]) ConversionLength() int {
//
//	return len(this.conversions)
//}
//
//func (this *ComposeBaseT[T]) ValidatorLength() int {
//
//	return len(this.validators)
//}
//
//func (this *ComposeBaseT[T]) Validate(target any) error {
//
//	return this.validators.Validate(target)
//}
//
//func (this *ComposeBaseT[T]) ValidateT(target T) error {
//
//	return this.validators.ValidateT(target)
//}
