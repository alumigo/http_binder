package addressable

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/schema/addressable"
)

type Conversion interface {
	addressable.Addressable
	Conversions() []conversion.Conversion
}

type ConversionStd[T any] struct {
	addressable.Addressable
	conversion.ConversionsTyped[T]
}

func NewConversion[T any](field *T, conversions ...conversion.ConversionT[T]) *ConversionStd[T] {

	result := &ConversionStd[T]{
		Addressable:      addressable.NewPointer(field),
		ConversionsTyped: conversions,
	}

	return result
}
