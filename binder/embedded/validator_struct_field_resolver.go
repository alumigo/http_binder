package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/binder/addressable"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/embedded"
	"github.com/aeralia/reflection/node/option"
)

type EmbeddedValidator interface {
	EmbeddedValidator() []addressable.Validator
}

func ValidatorFactory(a any) ([]addressable.Validator, bool) {

	v, ok := a.(EmbeddedValidator)
	if ok {
		return v.EmbeddedValidator(), true
	}

	return nil, false
}

func ValidatorStructFieldResolver(n node.Node) error {

	return embedded.ResolverStructField(ValidatorFactory, func(field node.Node, t addressable.Validator) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddValidators(t.Validators())
			return nil

		})(field)

	})(n)

}
