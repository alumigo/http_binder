package binder

import (
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/option"
	"github.com/alumigo/validator/validator"
)

func OptionValidator(validators ...validator.Validator) schema.Option {

	return option.NodeOf(func(bind Bind) error {

		bind.AddValidators(validators)

		return nil
	})

}
