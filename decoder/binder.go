package decoder

import (
	"net/http"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/http_server/decoder"
	accessor "github.com/aeralia/value/container"
)

type Binder[T any] struct {
	decoder.Decoder[func(accessor.KeyValueGetter) error]
	//parsers []conversion.Convertible

	types  parameter.Parameter
	binder binder.BinderT[T]
}

func NewBinder[T any](
	types parameter.Parameter,
	decoder decoder.Decoder[func(accessor.KeyValueGetter) error],
	convertable []conversion.Convertible,
	b binder.BinderT[T],
) *Binder[T] {

	result := &Binder[T]{
		types:   types,
		Decoder: decoder,
		//parsers: convertable,
	}

	binderParam, ok := b.ForParameter(types)
	if ok {

		binder.OptConvertiblesRecursive[T](convertable...)(binderParam)
		result.binder = binderParam
	}

	return result
}

func (this *Binder[T]) Unwrap() any {
	return this.Decoder
}

//func (s *Binder[T]) Initialize(target T) error {
//
//	target.Binder(binder.OptConvertiblesRecursive[T](s.parsers...)).ForParameter()
//
//	for i, bind := range target.Binder(binder.OptConvertiblesRecursive[T](s.parsers...)) {
//
//		b := bind.ForType(s.types)
//		if b == nil {
//			continue
//		}
//
//		b.AddConvertible(s.parsers...)
//
//		//for _, e := range binders {
//		//	e.AddConvertibles(s.parsers)
//		//}
//
//		//b, ok := bind.TypedForParameter(s.types)
//		//	b.AddConvertibles(s.parsers)
//		s.binders = append(s.binders, lo.Entry[int, binder.Binder[T]]{
//			Key:   i,
//			Value: b,
//		})
//
//	}
//
//	return nil
//}

//func (this *Bindable[Target]) ForSource(source http_server_source.Type) (decoder.Decoder[Target], bool) {
//
//	return decoder.UtilForSource(this, source)
//}

func (this *Binder[T]) Decode(req *http.Request, in T) (out T, err error) {

	if this.binder == nil {
		return in, nil
	}

	_, err = this.Decoder.Decode(req, func(value accessor.KeyValueGetter) error {

		_, err = this.binder.SetT(&in, value)

		return err
	})

	return in, err

}
