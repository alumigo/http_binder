package binder

import (
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
)

type EmbeddedValidator interface {
	EmbeddedValidator() []addressable.Validator
}

func EmbeddedValidatorExtractor(a any) ([]addressable.Validator, bool) {

	v, ok := a.(EmbeddedValidator)
	if ok {
		return v.EmbeddedValidator(), true
	}

	return nil, false
}

func OptionEmbeddedValidator(n schema.Node) error {

	return embedded.ResolverType(EmbeddedValidatorExtractor, func(field schema.Node, t addressable.Validator) error {

		return option.NodeOf(func(n Bind) error {

			n.AddValidators(t.Validators())
			return nil

		})(field)

	})(n)

}

func OptionEmbeddedValidatorStructField(n schema.Node) error {

	return embedded.ResolverStructField(EmbeddedValidatorExtractor, func(field schema.Node, t addressable.Validator) error {

		return option.NodeOf(func(n Bind) error {

			n.AddValidators(t.Validators())
			return nil

		})(field)

	})(n)

}
