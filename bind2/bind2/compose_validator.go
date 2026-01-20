package bind2

import (
	"slices"

	"github.com/aeralia/validator/validator"
	"github.com/gookit/goutil/arrutil"
)

type ComposeValidator[Type any] struct {
	validator validator.ValidatorsT[Type]
}

func (this *ComposeValidator[Type]) GetValidatorT() []validator.ValidatorT[Type] {

	return this.validator
}

func (this *ComposeValidator[Type]) SetValidatorT(validator []validator.ValidatorT[Type]) {

	this.validator = slices.Clip(validator)

}

func (this *ComposeValidator[Type]) SetValidator(validators []validator.Validator) {

	results := arrutil.Map(validators, func(input validator.Validator) (validator.ValidatorT[Type], bool) {
		asserted, ok := input.(validator.ValidatorT[Type])
		return asserted, ok
	})

	this.validator = append(this.validator, results...)
}

//func (this *ComposeValidator[Type]) ModifyValidator(modifier func([]validator.ValidatorT[Type]) []validator.ValidatorT[Type]) {
//
//	this.SetValidator(modifier(this.GetValidator()))
//
//}

func (this *ComposeValidator[Type]) Validate(validator Type) error {

	return this.validator.ValidateT(validator)
}
