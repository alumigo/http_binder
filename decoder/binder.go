package decoder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_server/decoder"
	accessor "github.com/aeralia/value/value"
	"net/http"
)

type BinderBinder[Target any] struct {
	Keys         []string
	Index        int
	Convertibles conversion.Convertibles
}

type Binder[Target binder.Bindable[Target]] struct {
	decoder.Decoder[func(accessor.KeyValueGetter) error]
	parsers []conversion.Convertible
	binders binder.Binders[Target]
	types   binder.Source
}

func NewBinder[Target binder.Bindable[Target]](
	types binder.Source,
	decoder decoder.Decoder[func(accessor.KeyValueGetter) error],
	convertable []conversion.Convertible,
) *Binder[Target] {

	result := &Binder[Target]{
		types:   types,
		Decoder: decoder,
		parsers: convertable,
	}

	return result
}

func (s *Binder[Target]) Unwrap() any {
	return s.Decoder
}

func (s *Binder[Target]) Initialize(target Target) error {

	for _, binder := range target.Binder() {

		b, ok := binder.ForType(s.types)
		if ok {
			b.AddConvertibles(s.parsers)
			s.binders = append(s.binders, b)
		}

	}

	return nil
}

//func (this *Binder[Target]) ForSource(source http_server_source.Source) (decoder.Decoder[Target], bool) {
//
//	return decoder.UtilForSource(this, source)
//}

func (s *Binder[Target]) Decode(req *http.Request, in Target) (out Target, err error) {

	ptrIn := &in

	var ok bool
	_, err = s.Decoder.Decode(req, func(value accessor.KeyValueGetter) error {
		ok, err = s.binders.Set(ptrIn, value)
		return err
	})

	if !ok || err != nil {

		return in, nil
	}

	return *ptrIn, nil

}
