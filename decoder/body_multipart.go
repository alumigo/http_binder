package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
)

func BodyMultipart[T any]() decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](
			parameter.Body,
			decoder.NewMultipart(decoder.MultipartOptionMaxMemory(32<<20)),
			binder.OptionConversion(conversion.Http()...),
			binder.OptionEmbeddedValidator,
			binder.OptionEmbeddedValidatorStructField,
			binder.OptionEmbeddedConversion,
			binder.OptionEmbeddedConversionStructField,
		),
	)

}
