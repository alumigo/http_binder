package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/binder/addressable"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/embedded"
	"github.com/aeralia/reflection/node/option"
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

func ConversionStructField(n node.Node) error {

	return embedded.ResolverStructField(ConversionFactory, func(field node.Node, t addressable.Conversion) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddConversions(t.Conversions())
			return nil

		})(field)

	})(n)

}
