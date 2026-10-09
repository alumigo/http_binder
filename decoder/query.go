package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
)

func Query[T any]() decoder.DecoderT[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](
			parameter.Query,
			decoder.NewQueryDefault(),
			binder.OptionConversion(conversion.Http()...),
		),
	)

}
