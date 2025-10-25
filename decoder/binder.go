package decoder

import (
	"net/http"

	"github.com/aeralia/conversion/conversion"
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

type Binder[Target binder.Bindable] struct {
	decoder.Decoder[func(accessor.KeyValueGetter) error]
	parsers []conversion.Convertible
	//binders binder.Binders[Target]
	binders []lo.Entry[int, []binder.Binder]
	types   source.Source
}

func NewBinder[Target binder.Bindable](
	types source.Source,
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

	for i, bind := range target.Binder() {

		binders := bind.Initialize(s.types, s.parsers)
		if len(binders) == 0 {
			continue
		}

		//b, ok := bind.ForType(s.types)
		//	b.AppendConvertibles(s.parsers)
		s.binders = append(s.binders, lo.Entry[int, []binder.Binder]{
			Key:   i,
			Value: binders,
		})

	}

	return nil
}

//func (this *Binder[Target]) ForSource(source http_server_source.Source) (decoder.Decoder[Target], bool) {
//
//	return decoder.UtilForSource(this, source)
//}

func (s *Binder[Target]) Decode(req *http.Request, in Target) (out Target, err error) {

	ptrIn := &in

	binders := in.Binder()

	_, err = s.Decoder.Decode(req, func(value accessor.KeyValueGetter) error {

		for _, values := range s.binders {
			for _, bind := range values.Value {
				err = bind.SetToBinder(binders[values.Key], value)
				if err != nil {
					panic(err)
				}
			}
		}

		return err
	})

	if err != nil {

		return in, nil
	}

	return *ptrIn, nil

}
