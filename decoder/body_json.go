package decoder

import (
	"github.com/alumigo/conversion"
	"github.com/alumigo/function"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/parameter"
	"github.com/alumigo/http_server/decoder"
	sonicDecoder "github.com/alumigo/sonic/decoder"
)

func BodyJson[T any]() decoder.Decoder[T] {

	return function.ReturnOrPanic(NewBinderDefault[T](
		parameter.Body,
		sonicDecoder.NewJsonSonic(),
		binder.OptionConversion(conversion.Json()...),
		binder.OptionEmbeddedValidator,
		binder.OptionEmbeddedValidatorStructField,
		binder.OptionEmbeddedConversion,
		binder.OptionEmbeddedConversionStructField,
	))

}
