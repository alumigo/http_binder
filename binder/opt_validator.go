package binder

import (
	"github.com/aeralia/validator/validator"
)

func OptValidator(validators ...validator.Validator) Option {

	return func(bind Bind) error {

		bind.AddValidators(validators)

		return nil
	}
}
