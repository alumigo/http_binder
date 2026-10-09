package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
)

func Header[T any]() decoder.DecoderT[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](
			parameter.Header,
			decoder.NewHeader(),
			binder.OptionConversion(conversion.Http()...),
		),
	)

}
