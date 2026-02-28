package decoder

//
//import (
//	"errors"
//	"reflect"
//
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/function/function"
//	"github.com/aeralia/http_binder/bindable"
//	"github.com/aeralia/http_binder/parameter"
//	"github.com/aeralia/http_server/decoder"
//	accessor "github.com/aeralia/value/container"
//)
//
//func NewBindableX[Target bindable.Bindable[Target]](
//	types parameter.Parameter,
//	decoder decoder.DecoderT[func(accessor.GetKeyValue) error],
//	convertable []conversion.Conversion,
//) *Binder[Target] {
//
//	return function.OrPanic(NewBindable[Target](types, decoder, convertable))
//}
//
//func NewBindable[Target bindable.Bindable[Target]](
//	types parameter.Parameter,
//	decoder decoder.DecoderT[func(accessor.GetKeyValue) error],
//	convertable []conversion.Conversion,
//) (*Binder[Target], error) {
//
//	var val Target
//	var rVal reflect.Value
//
//	Type := reflect.TypeOf(val)
//	if Type.ComposeTypeKind() == reflect.Pointer {
//		rVal = reflect.New(Type.Elem())
//
//	} else {
//		rVal = reflect.New(Type).Elem()
//	}
//
//	if rVal.Type() == Type {
//
//		v := rVal.Interface().(Target)
//		return NewBinder[Target](
//			types,
//			decoder,
//			convertable,
//			v.Binder(),
//		), nil
//	}
//
//	return nil, errors.New("invalid Target type")
//
//}
