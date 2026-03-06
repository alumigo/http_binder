package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/value/node"
	"github.com/aeralia/value/node/option"
)

func OptConversion(Conversions ...conversion.Conversion) node.Option {

	return option.NodeOf(func(bind Bind) error {

		bind.AddConversions(Conversions)

		return nil
	})

}
