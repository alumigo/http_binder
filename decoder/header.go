package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
)

func Header[T any]() decoder.DecoderT[T] {

	return function.OrPanic(NewBinderDefault[T](parameter.Header, decoder.NewHeader(), binder.OptConversion(conversion.Http()...)))

}
