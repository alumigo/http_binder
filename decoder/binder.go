package decoder

import (
	"net/http"
	"reflect"

	accessor "github.com/alumigo/container"
	"github.com/alumigo/errors"
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/http_binder/binder/embedded"
	"github.com/alumigo/http_server/decoder"
	errors2 "github.com/alumigo/http_server/errors"
	"github.com/alumigo/schema"
)

type Binder[T any] struct {
	decoder.DecoderT[func(accessor.MapGetValue) error]
	binder binder.Bind
}

func NewBinderDefault[T any](
	types string,
	decoder decoder.DecoderT[func(accessor.MapGetValue) error],
	options ...schema.Option,
) (*Binder[T], error) {

	options = append(options, binder.OptTagKey([]string{types}))

	return NewBinder[T](
		decoder,
		append(options,
			embedded.ConversionStructField,
			embedded.ValidatorStructFieldResolver,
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
		return nil, errors.NewArgument("cannot create binder for type T", nil)
	}

	result := &Binder[T]{
		binder:   b,
		DecoderT: decoder,
	}
	return result, err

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
