package option

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/option"
)

func Conversion(Conversions ...conversion.Conversion) node.Option {

	return option.NodeOf(func(bind binder.Bind) error {

		bind.AddConversions(Conversions)

		return nil
	})

}
