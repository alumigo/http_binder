package embedded

import (
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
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

func ValidatorStructFieldResolver(n schema.Node) error {

	return embedded.ResolverStructField(ValidatorFactory, func(field schema.Node, t addressable.Validator) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddValidators(t.Validators())
			return nil

		})(field)

	})(n)

}
