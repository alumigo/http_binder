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

func ConversionResolver(n node.Node) error {

	return embedded.ResolverStructField(ConversionFactory, func(field node.Node, t addressable.Conversion) error {

		return option.NodeOf(func(n binder.Bind) error {

			n.AddConversions(t.Conversions())
			return nil

		})(field)

	})(n)

}

//type Conversion[T any] struct {
//	addressable.Addressable
//	conversion.ConversionsT[T]
//}
//
//func NewConversion[T any](field *T, conversions ...conversion.ConversionT[T]) *Conversion[T] {
//
//	result := &Conversion[T]{
//		Addressable:  addressable.NewPointer(field),
//		ConversionsT: conversions,
//	}
//
//	return result
//}
//
//func (this *Conversion[T]) Apply(n node.Node) error {
//
//	bind, ok := n.(binder.Bind)
//	if ok {
//		bind.AddConversions(this.Conversions())
//	}
//
//	return nil
//}
