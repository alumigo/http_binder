package addressable

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node/addressable"
)

type Conversion interface {
	addressable.Addressable
	Conversions() []conversion.Conversion
	//Apply(bind node.Node) error
}

type ConversionStd[T any] struct {
	addressable.Addressable
	conversion.ConversionsT[T]
}

func NewConversion[T any](field *T, conversions ...conversion.ConversionT[T]) *ConversionStd[T] {

	result := &ConversionStd[T]{
		Addressable:  addressable.NewPointer(field),
		ConversionsT: conversions,
	}

	return result
}

//func (this *ConversionStd[T]) Apply(n node.Node) error {
//
//	bind, ok := n.(binder.Bind)
//	if ok {
//
//		return bind.Option(option.Conversion(this.Conversions()...))
//	}
//
//	return nil
//}
