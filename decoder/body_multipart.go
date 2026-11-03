package decoder

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
)

func BodyMultipart[T any](maxMemory int64) decoder.Decoder[T] {

	return function.ReturnOrPanic(
		NewBinderDefault[T](
			parameter.Body,
			decoder.NewMultipart(decoder.MultipartOptionMaxMemory(maxMemory)),
			binder.OptionConversion(conversion.Http()...),
			//binder.OptionEmbeddedValidator,
			//binder.OptionEmbeddedValidatorStructField,
			//binder.OptionEmbeddedConversion,
			//binder.OptionEmbeddedConversionStructField,
		),
	)

}
