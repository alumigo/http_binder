package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
)

func BodyMultipart[T any]() decoder.DecoderT[T] {

	return function.OrPanic(NewBinderDefault[T](
		parameter.Body,
		decoder.NewMultipart(decoder.MultipartOptMaxMemory(32<<20)),
		binder.OptConversion(conversion.Http()...)),
	)

}
