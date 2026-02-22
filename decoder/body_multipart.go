package decoder

import (
	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_binder/binder/option"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/http_server/decoder"
)

func BodyMultipart[T any]() decoder.DecoderT[T] {

	return function.OrPanic(NewBinderDefault[T](
		parameter.Body,
		decoder.NewMultipart(decoder.MultipartOptMaxMemory(32<<20)),
		option.Conversion(conversion_type.Http()...)),
	)

}
