package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/binder/addressable"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/embedded"
	"github.com/aeralia/reflection/node/option"
)

func Conversion(n node.Node) error {

	return embedded.ResolverType(ConversionFactory, func(field node.Node, t addressable.Conversion) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddConversions(t.Conversions())
			return nil

		})(field)

	})(n)

}
