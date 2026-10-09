package embedded

import (
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
)

func Conversion(n schema.Node) error {

	return embedded.ResolverType(StructFieldConversionFactory, func(field schema.Node, t addressable.Conversion) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddConversions(t.Conversions())

			return nil

		})(field)

	})(n)

}
