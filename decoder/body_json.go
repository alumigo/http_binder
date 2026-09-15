package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
	sonicDecoder "github.com/alumigo/sonic/decoder"
)

func BodyJson[T any]() decoder.DecoderT[T] {

	return function.OrPanic(NewBinderDefault[T](
		parameter.Body,
		sonicDecoder.NewJsonSonic(),
		binder.OptConversion(conversion.Json()...)),
	)

}
