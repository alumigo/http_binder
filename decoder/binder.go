package decoder

import (
	"net/http"
	"reflect"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_binder/binder/embedded"
	"github.com/aeralia/http_binder/binder/option"
	"github.com/aeralia/http_server/decoder"
	errors2 "github.com/aeralia/http_server/errors"
	"github.com/aeralia/reflection/node"
	accessor "github.com/aeralia/value/container"
)

type Binder[T any] struct {
	decoder.DecoderT[func(accessor.MapGetValue) error]
	binder binder.Bind
}

func NewBinderDefault[T any](
	types string,
	decoder decoder.DecoderT[func(accessor.MapGetValue) error],
	options ...node.Option,
) (*Binder[T], error) {

	options = append(options, option.TagKey([]string{types}))

	return NewBinder[T](
		decoder,
		append(options,
			//[]embedded.Schema{
			embedded.ConversionStructField,
			embedded.ValidatorStructFieldResolver,
			//},
		),
	)

}

func NewBinder[T any](
	decoder decoder.DecoderT[func(accessor.MapGetValue) error],
	options []node.Option,
	// optionResolvers []embedded.Schema,
) (*Binder[T], error) {

	var t T
	b, ok, err := binder.AutoWithOptionRecursiveFromReflection(reflect.TypeOf(t), options...)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.NewArgument("cannot create binder for type T", nil)
	}

	//for _, optionResolver := range optionResolvers {
	//	//err = b.OptionRecursive(embedded.ToBindOption(optionResolver))
	//	//if err != nil {
	//	//	return nil, err
	//	//}
	//	_ = optionResolver
	//}

	result := &Binder[T]{
		binder:   b,
		DecoderT: decoder,
	}
	return result, err

	//binderParam, ok := b.ForParameter(types)
	//if ok {
	//	binderParamT := binderParam.(binder.BinderT[T])
	//	binder.OptConvertiblesRecursive[T](option...)(binderParamT)
	//	result.binder = binderParamT
	//}
	//
	//return result
}

func (this *Binder[T]) Unwrap() any {
	return this.DecoderT
}

func (this *Binder[T]) Schema() node.Node {

	return this.binder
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
//		//	e.AddConversions(s.parsers)
//		//}
//
//		//b, ok := bind.TypedForParameter(s.types)
//		//	b.AddConversions(s.parsers)
//		s.binders = append(s.binders, lo.Entry[int, binder.Binder[T]]{
//			Key:   i,
//			Value: b,
//		})
//
//	}
//
//	return nil
//}

//func (this *Bindable[Target]) ForSource(source http_server_source.Type) (decoder.DecoderT[Target], bool) {
//
//	return decoder.UtilForSource(this, source)
//}

func (this *Binder[T]) DecodeT( /*rr decoder.Request,*/ req *http.Request, in T) (out T, err error) {

	if this.binder == nil {
		return in, nil
	}

	_, err = this.DecoderT.DecodeT( /*rr,*/ req, func(value accessor.MapGetValue) error {

		_, err = this.binder.Set(&in, value)

		return errors2.NewInput(err)
	})

	return in, err

}
