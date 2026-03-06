package binder

import (
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/node"
	"github.com/aeralia/value/node/option"
)

func OptValidator(validators ...validator.Validator) node.Option {

	return option.NodeOf(func(bind Bind) error {

		bind.AddValidators(validators)

		return nil
	})

}
