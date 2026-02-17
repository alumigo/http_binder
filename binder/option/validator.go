package option

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/option"
	"github.com/aeralia/validator/validator"
)

func Validator(validators ...validator.Validator) node.Option {

	return option.NodeOf(func(bind binder.Bind) error {

		bind.AddValidators(validators)

		return nil
	})

}
