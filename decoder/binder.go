package decoder

import (
	errors3 "errors"
	"net/http"
	"reflect"

	accessor "github.com/alumigo/container"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_server/decoder"
	errors2 "github.com/alumigo/http_server/errors"
	"github.com/alumigo/schema"
)

type Binder[T any] struct {
	decoder.DecoderT[func(accessor.MapGetValue) error]
	binder binder.Bind
	decoder.ComposeFilter[T]
}

func NewBinderDefault[T any](
	types string,
	decoder decoder.DecoderT[func(accessor.MapGetValue) error],
	options ...schema.Option,
) (*Binder[T], error) {

	options = append(options, binder.OptionTagKey([]string{types}))

	return NewBinder[T](
		decoder,
		append(options,
			binder.OptionEmbeddedConversionStructField,
			binder.OptionEmbeddedStructField,
		),
	)
}

func NewBinder[T any](
	decoder decoder.DecoderT[func(accessor.MapGetValue) error],
	options []schema.Option,
) (*Binder[T], error) {

	var t T
	b, ok, err := binder.AutoWithOptionRecursiveFromReflection(reflect.TypeOf(t), options...)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors3.New("cannot create binder for type T")
	}

	result := &Binder[T]{
		binder:   b,
		DecoderT: decoder,
	}
	result.ComposeFilter.DecoderT = result

	return result, err

}

func (this Binder[T]) Filter(
	fn func(decoder.Decoder) (bool, error),
) (decoder.Decoder, bool, error) {

	return this.ComposeFilter.Filter(fn)

}

func (this Binder[T]) FilterT(
	fn func(decoder.DecoderT[T]) (bool, error),
) (decoder.DecoderT[T], bool, error) {

	return this.ComposeFilter.FilterT(fn)
}

func (this *Binder[T]) Unwrap() any {
	return this.DecoderT
}

func (this *Binder[T]) Schema() schema.Node {

	return this.binder
}

func (this *Binder[T]) DecodeT(req *http.Request, in T) (out T, err error) {

	if this.binder == nil {
		return in, nil
	}

	_, err = this.DecoderT.DecodeT(req, func(value accessor.MapGetValue) error {

		_, err = this.binder.Set(&in, value)

		return errors2.NewInput(err)
	})

	return in, err

}
