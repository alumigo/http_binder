package binder

import (
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
)

// EmbeddedStructFieldConversion
// defines an interface for types providing embedded conversions to work with addressable.Conversion.
type EmbeddedStructFieldConversion interface {
	EmbeddedConversion() []addressable.Conversion
}

func EmbeddedConversionExtractor(a any) ([]addressable.Conversion, bool) {

	v, ok := a.(EmbeddedStructFieldConversion)
	if ok {
		return v.EmbeddedConversion(), true
	}

	return nil, false
}

func OptionEmbeddedConversion(n schema.Node) error {

	return embedded.ResolverType(EmbeddedConversionExtractor, func(field schema.Node, conversion addressable.Conversion) error {

		return option.NodeOf(func(n Bind) error {

			n.AddConversions(conversion.Conversions())

			return nil

		})(field)

	})(n)

}

func OptionEmbeddedConversionStructField(n schema.Node) error {

	return embedded.ResolverStructField(EmbeddedConversionExtractor, func(field schema.Node, t addressable.Conversion) error {

		return option.NodeOf(func(n Bind) error {

			n.AddConversions(t.Conversions())
			return nil

		})(field)

	})(n)

}
