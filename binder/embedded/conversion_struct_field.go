package embedded

import (
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
)

type EmbeddedConversion interface {
	EmbeddedConversion() []addressable.Conversion
}

func ConversionFactory(a any) ([]addressable.Conversion, bool) {

	v, ok := a.(EmbeddedConversion)
	if ok {
		return v.EmbeddedConversion(), true
	}

	return nil, false
}

func ConversionStructField(n schema.Node) error {

	return embedded.ResolverStructField(ConversionFactory, func(field schema.Node, t addressable.Conversion) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddConversions(t.Conversions())
			return nil

		})(field)

	})(n)

}
