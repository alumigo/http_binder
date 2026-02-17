package addressable

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/addressable"
)

//type EmbeddedConversion interface {
//	EmbeddedConversion() []node.AddressableOption
//}
//
//func ConversionFactory(a any) ([]node.AddressableOption, bool) {
//
//	v, ok := a.(EmbeddedConversion)
//	if ok {
//		return v.EmbeddedConversion(), true
//	}
//
//	return nil, false
//}
//
//func ConversionResolver(node node.Node) error {
//
//	return embedded.OptionStructField(ConversionFactory)(node)
//}

type Conversion[T any] struct {
	addressable.Addressable
	conversion.ConversionsT[T]
}

func NewConversion[T any](field *T, conversions ...conversion.ConversionT[T]) *Conversion[T] {

	result := &Conversion[T]{
		Addressable:  addressable.NewPointer(field),
		ConversionsT: conversions,
	}

	return result
}

func (this *Conversion[T]) Apply(n node.Node) error {

	bind, ok := n.(binder.Bind)
	if ok {
		bind.AddConversions(this.Conversions())
	}

	return nil
}
