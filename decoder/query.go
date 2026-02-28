package decoder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_binder/binder/option"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/http_server/decoder"
)

func Query[T any]() decoder.DecoderT[T] {

	return function.OrPanic(NewBinderDefault[T](parameter.Query, decoder.NewQueryDefault(), option.OptConversion(conversion.Http()...)))

}
