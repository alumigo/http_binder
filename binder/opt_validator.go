package binder

import (
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/option"
	"github.com/aeralia/validator/validator"
)

func OptValidator(validators ...validator.Validator) node.Option {

	return option.NodeOf(func(bind Bind) error {

		bind.AddValidators(validators)

		return nil
	})

}
