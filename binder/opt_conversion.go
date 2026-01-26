package binder

import (
	"github.com/aeralia/conversion/conversion"
)

func OptConversion(Conversions ...conversion.Conversion) Option {

	return func(bind Bind) error {

		bind.AddConversions(Conversions)

		return nil
	}
}
