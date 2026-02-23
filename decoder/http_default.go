package decoder

//import (
//	conversion_type "github.com/aeralia/conversion/type"
//	"github.com/aeralia/function/function"
//	"github.com/aeralia/http_binder/binder/option"
//	"github.com/aeralia/http_binder/parameter"
//	"github.com/aeralia/http_server/decoder"
//)
//
//func HttpDefault[T any]() []decoder.DecoderT[T] {
//
//	return []decoder.DecoderT[T]{
//		function.OrPanic(NewBinderDefault[T](parameter.PathBinder, decoder.NewPath(), option.Conversion(conversion_type.Http()...))),
//		function.OrPanic(NewBinderDefault[T](parameter.Query, decoder.NewQueryDefault(), option.Conversion(conversion_type.Http()...))),
//		function.OrPanic(NewBinderDefault[T](parameter.Body, decoder.NewUrlEncodedDefault(), option.Conversion(conversion_type.Http()...))),
//		function.OrPanic(NewBinderDefault[T](parameter.Body, decoder.NewJson(), option.Conversion(conversion_type.Json()...))),
//		function.OrPanic(NewBinderDefault[T](parameter.Body, decoder.NewMultipart(decoder.MultipartOptMaxMemory(32<<20)), option.Conversion(conversion_type.Http()...))),
//		function.OrPanic(NewBinderDefault[T](parameter.Header, decoder.NewHeader(), option.Conversion(conversion_type.Http()...))),
//	}
//}
