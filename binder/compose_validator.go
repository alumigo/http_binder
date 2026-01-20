package binder

import (
	"slices"

	"github.com/aeralia/validator/validator"
)

type ComposeValidator[Type any] struct {
	validator validator.ValidatorsT[Type]
}

func (this *ComposeValidator[Type]) GetValidator() []validator.ValidatorT[Type] {

	return this.validator
}

func (this *ComposeValidator[Type]) SetValidator(validator []validator.ValidatorT[Type]) {

	this.validator = slices.Clip(validator)

}

func (this *ComposeValidator[Type]) ModifyValidator(modifier func([]validator.ValidatorT[Type]) []validator.ValidatorT[Type]) {

	this.SetValidator(modifier(this.GetValidator()))

}

func (this *ComposeValidator[Type]) Validate(validator Type) error {

	return this.validator.ValidateT(validator)
}
