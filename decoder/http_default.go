package decoder

import (
	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/http_server/decoder"
)

func HttpDefault[T any]() []decoder.DecoderT[T] {

	return []decoder.DecoderT[T]{
		function.OrPanic(NewBinderDefault[T](parameter.Query, decoder.NewQueryDefault(), binder.OptConversion(conversion_type.Http()...))),
		function.OrPanic(NewBinderDefault[T](parameter.Body, decoder.NewUrlEncodedDefault(), binder.OptConversion(conversion_type.Http()...))),
		function.OrPanic(NewBinderDefault[T](parameter.Body, decoder.NewJson(), binder.OptConversion(conversion_type.Json()...))),
		function.OrPanic(NewBinderDefault[T](parameter.Body, decoder.NewMultipart(decoder.MultipartOptMaxMemory(32<<20)), binder.OptConversion(conversion_type.Http()...))),
		function.OrPanic(NewBinderDefault[T](parameter.Header, decoder.NewHeader(), binder.OptConversion(conversion_type.Http()...))),
	}
}
