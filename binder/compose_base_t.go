package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/validator/validator"
)

type ComposeBaseT[T any] struct {
	validators  validator.ValidatorsT[T]
	conversions conversion.ConversionsT[T]
	//metadata    []any
}

func (this *ComposeBaseT[T]) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
}

func (this *ComposeBaseT[T]) AddValidators(validators []validator.Validator) {

	this.validators.AddValidators(validators)
}

func (this *ComposeBaseT[T]) ConversionLength() int {

	return len(this.conversions)
}

func (this *ComposeBaseT[T]) ValidatorLength() int {

	return len(this.validators)
}

func (this *ComposeBaseT[T]) Validate(target any) error {

	return this.validators.Validate(target)
}

func (this *ComposeBaseT[T]) ValidateT(target *T) error {

	return this.validators.ValidateT(*target)
}

//func (this *ComposeBaseT[T]) Metadata() *[]any {
//
//	return &this.metadata
//}

//func (this *ComposeBaseT[T]) SchemaMetadata() []any {
//
//	result := make([]any, 0, len(this.metadata)+2)
//
//	result = append(result, this.metadata...)
//
//	if len(this.validators) > 0 {
//		result = append(result, this.validators)
//	}
//
//	if len(this.conversions) > 0 {
//		result = append(result, this.conversions)
//	}
//
//	return this.metadata
//}
