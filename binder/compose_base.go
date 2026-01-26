package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/validator/validator"
)

type ComposeBase struct {
	validators  validator.Validators
	conversions conversion.Conversions
}

func (this *ComposeBase) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
}

func (this *ComposeBase) AddValidators(validators []validator.Validator) {

	this.validators.AddValidators(validators)
}

func (this *ComposeBase) ConversionLength() int {

	return len(this.conversions)
}

func (this *ComposeBase) ValidatorLength() int {

	return len(this.validators)
}
