package binder

import (
	"slices"

	"github.com/aeralia/validator/validator"
)

type ComposeValidator[Type any] struct {
	validator validator.Validators[Type]
}

func (this *ComposeValidator[Type]) GetValidator() []validator.Validator[Type] {

	return this.validator
}

func (this *ComposeValidator[Type]) SetValidator(validator []validator.Validator[Type]) {

	this.validator = slices.Clip(validator)

}

func (this *ComposeValidator[Type]) ModifyValidator(modifier func([]validator.Validator[Type]) []validator.Validator[Type]) {

	this.SetValidator(modifier(this.GetValidator()))

}

func (this *ComposeValidator[Type]) Validate(validator Type) error {

	return this.validator.Validate(validator)
}
