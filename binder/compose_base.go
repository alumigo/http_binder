package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/validator/validator"
//)
//
//type ComposeBase struct {
//	validators  validator.Validators
//	conversions conversion.Conversions
//	//metadata    []any
//}
//
//func (this *ComposeBase) AddConversions(conversions []conversion.Conversion) {
//
//	this.conversions.AddConversions(conversions)
//}
//
//func (this *ComposeBase) AddValidators(validators []validator.Validator) {
//
//	this.validators.AddValidators(validators)
//}
//
//func (this *ComposeBase) ConversionLength() int {
//
//	return len(this.conversions)
//}
//
//func (this *ComposeBase) ValidatorLength() int {
//
//	return len(this.validators)
//}
//
////func (this *ComposeBase) Metadata() *[]any {
////
////	return &this.metadata
////}
////
////func (this *ComposeBase) SchemaMetadata() []any {
////
////	result := make([]any, 0, len(this.metadata)+2)
////
////	result = append(result, this.metadata...)
////
////	if len(this.validators) > 0 {
////		result = append(result, this.validators)
////	}
////
////	if len(this.conversions) > 0 {
////		result = append(result, this.conversions)
////	}
////
////	return this.metadata
////}
