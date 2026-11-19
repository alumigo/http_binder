package decoder

import (
	errors3 "errors"
	"fmt"
	"net/http"
	"reflect"

	"github.com/alumigo/binder"
	accessor "github.com/alumigo/container"
	"github.com/alumigo/http_server/decoder"
	errors2 "github.com/alumigo/http_server/errors"
	"github.com/alumigo/schema"
)

type Binder[T any] struct {
	decoder.Decoder[func(accessor.MapGetValue) error]
	binder binder.Bind
}

func NewBinderDefault[T any](
	types string,
	decoder decoder.Decoder[func(accessor.MapGetValue) error],
	options ...schema.Traverser,
) (*Binder[T], error) {

	options = append(options, binder.OptionTagKey([]string{types}))

	return NewBinder[T](
		decoder,
		append(options,
			binder.OptionEmbeddedStructField,
			binder.OptionEmbeddedValidator,
			binder.OptionEmbeddedValidatorStructField,
			binder.OptionEmbeddedConversion,
			binder.OptionEmbeddedConversionStructField,
		),
	)
}

func NewBinderDefaultEmbeddedParam[T any](
	types string,
	decoder decoder.Decoder[func(accessor.MapGetValue) error],
	embeddedParam any,
	options ...schema.Traverser,
) (*Binder[T], error) {

	options = append(options, binder.OptionTagKey([]string{types}))

	return NewBinder[T](
		decoder,
		append(options,
			binder.OptionEmbeddedStructFieldParam(embeddedParam),
			binder.OptionEmbeddedValidatorParam(embeddedParam),
			binder.OptionEmbeddedValidatorStructFieldParam(embeddedParam),
			binder.OptionEmbeddedConversionParam(embeddedParam),
			binder.OptionEmbeddedConversionStructFieldParam(embeddedParam),
		),
	)
}

func NewBinder[T any](
	decoder decoder.Decoder[func(accessor.MapGetValue) error],
	options []schema.Traverser,
) (*Binder[T], error) {

	var t T
	b, ok, err := binder.AutoFromReflection(reflect.TypeOf(t), binder.OptionRecursive(binder.Options(options...)))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors3.New(fmt.Sprintf("cannot create binder for type %s", reflect.TypeOf(t).String()))
	}

	result := &Binder[T]{
		binder:  b,
		Decoder: decoder,
	}

	return result, err

}

//func (this *Binder[T]) Iterate(yield func(decoder.Decoder[T]) bool) {
//
//	yield(this)
//}

//func (this *Binder[T]) IterateAny(yield func(decoder.DecoderAny) bool) {
//
//	yield(this)
//
//}

func (this *Binder[T]) Unwrap() any {
	return this.Decoder
}

func (this *Binder[T]) Schema() schema.Schema {

	return this.binder
}

func (this *Binder[T]) Decode(req *http.Request, in T) (out T, err error) {

	if this.binder == nil {
		return in, nil
	}

	_, err = this.Decoder.Decode(req, func(value accessor.MapGetValue) error {

		_, err = this.binder.SetAny(&in, value)

		return errors2.NewInput(err)
	})

	return in, err

}
