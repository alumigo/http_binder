package decoder

import (
	"net/http"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/bindable"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/http_server/decoder"
	accessor "github.com/aeralia/value/container"
	"github.com/samber/lo"
)

type BinderBinder[Target any] struct {
	Keys         []string
	Index        int
	Convertibles conversion.Convertibles
}

type Binder[Target bindable.Bindable[T], T any] struct {
	decoder.Decoder[func(accessor.KeyValueGetter) error]
	parsers []conversion.Convertible
	//binders binder.Binders[Target]
	binders []lo.Entry[int, binder.Binder[T]]
	types   source.Type
}

func NewBinder[Target bindable.Bindable[T], T any](
	types source.Type,
	decoder decoder.Decoder[func(accessor.KeyValueGetter) error],
	convertable []conversion.Convertible,
) *Binder[Target, T] {

	result := &Binder[Target, T]{
		types:   types,
		Decoder: decoder,
		parsers: convertable,
	}

	return result
}

func (s *Binder[Target, T]) Unwrap() any {
	return s.Decoder
}

func (s *Binder[Target, T]) Initialize(target Target) error {

	for i, bind := range target.Binder() {

		b := bind.ForType(s.types)
		if b == nil {
			continue
		}

		b.AddConvertible(s.parsers...)

		//for _, e := range binders {
		//	e.AddConvertibles(s.parsers)
		//}

		//b, ok := bind.TypedForParameter(s.types)
		//	b.AddConvertibles(s.parsers)
		s.binders = append(s.binders, lo.Entry[int, binder.Binder[T]]{
			Key:   i,
			Value: b,
		})

	}

	return nil
}

//func (this *Binder[Target]) ForSource(source http_server_source.Type) (decoder.Decoder[Target], bool) {
//
//	return decoder.UtilForSource(this, source)
//}

func (s *Binder[Target, T]) Decode(req *http.Request, in T) (out T, err error) {

	//ptrIn := &in

	//binders := in.Binder()

	_, err = s.Decoder.Decode(req, func(value accessor.KeyValueGetter) error {

		for _, values := range s.binders {
			//for _, bind := range values.Value {
			_, err = values.Value.Set(&in, value)
			if err != nil {
				panic(err)
			}
			//}
		}

		return err
	})

	return in, err

}
