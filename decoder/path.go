package decoder

import (
	decoder2 "github.com/aeralia/chi/decoder"
	conversion_type "github.com/aeralia/conversion/type"
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_binder/binder/option"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/http_server/decoder"
)

func Path[T any]() decoder.DecoderT[T] {

	return function.OrPanic(NewBinderDefault[T](parameter.Path, decoder2.NewPath(), option.Conversion(conversion_type.Http()...)))

}
