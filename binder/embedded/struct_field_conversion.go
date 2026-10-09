package embedded

import (
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
)

// StructFieldConversion
// defines an interface for types providing embedded conversions to work with addressable.Conversion.
type StructFieldConversion interface {
	EmbeddedConversion() []addressable.Conversion
}

func StructFieldConversionFactory(a any) ([]addressable.Conversion, bool) {

	v, ok := a.(StructFieldConversion)
	if ok {
		return v.EmbeddedConversion(), true
	}

	return nil, false
}

func StructFieldConversionOption(n schema.Node) error {

	return embedded.ResolverStructField(StructFieldConversionFactory, func(field schema.Node, t addressable.Conversion) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddConversions(t.Conversions())
			return nil

		})(field)

	})(n)

}
