package embedded

import (
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
)

func ValidatorResolver(n schema.Node) error {

	return embedded.ResolverType(ValidatorFactory, func(field schema.Node, t addressable.Validator) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddValidators(t.Validators())
			return nil

		})(field)

	})(n)

}
