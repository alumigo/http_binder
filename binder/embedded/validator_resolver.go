package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/binder/addressable"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/embedded"
	"github.com/aeralia/reflection/node/option"
)

func ValidatorResolver(n node.Node) error {

	return embedded.ResolverType(ValidatorFactory, func(field node.Node, t addressable.Validator) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddValidators(t.Validators())
			return nil

		})(field)

	})(n)

}
