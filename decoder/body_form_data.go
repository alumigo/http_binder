package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
)

func BodyFormData[T any]() decoder.DecoderT[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](
			parameter.Body,
			decoder.NewUrlEncodedDefault(),
			binder.OptionConversion(conversion.Http()...),
		),
	)

}
