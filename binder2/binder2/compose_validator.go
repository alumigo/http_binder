package binder2

import (
	"slices"

	"github.com/aeralia/validator/validator"
)

type ComposeValidator[Type any /*, Return any*/] struct {
	validator validator.Validators[Type]
	//returns   Return
}

//func (this *ComposeValidator[Type, Return]) Validator(options ...func(OptionValidator[Type])) Return {
//
//	for _, option := range options {
//		option(this)
//	}
//	return this.returns
//}

func (this *ComposeValidator[Type /*, Return*/]) GetValidators() validator.Validator[Type] {

	return this.validator
}

func (this *ComposeValidator[Type /*, Return*/]) AddValidators(validator ...validator.Validator[Type]) /*Return*/ {

	this.validator = slices.Clip(append(this.validator, validator...))
	//return this.returns

}

func (this *ComposeValidator[Type /*, Return*/]) Validate(validator Type) error {

	return this.validator.Validate(validator)
}
