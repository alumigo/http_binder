package encoder

import (
	errors2 "errors"
	"reflect"
	"time"
	"unsafe"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/helper"
	"github.com/elnormous/contenttype"
)

type Binder[T any] struct {
	binder binder.Bind
	node   node.Node
	isPtr  bool
	encoder.WrapEncoder[T]
	encoder   encoder.EncoderT[any]
	component component.Component
}

func NewBinder[T any](
	component component.Component,
	tags map[string]string,
	Encoder encoder.EncoderT[any],
	options ...node.Option,
) (*Binder[T], error) {

	var t T
	b, ok, err := binder.AutoWithOptionRecursiveFromReflection(reflect.TypeOf(t), options...)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.NewArgument("cannot create binder for type T", nil)
	}

	skips := []reflect.Type{
		reflect.TypeOf(time.Time{}),
	}

	n := b.FieldModify(skips, helper.ReplaceTag(tags))
	ptr, ptrOk := n.(*node.Pointer)
	if ptrOk {

		n = ptr.Element()
		_, ptrPtrOk := n.(*node.Pointer)
		if ptrPtrOk {
			return nil, errors.NewArgument("encoder does not support pointer to pointer", nil)
		}
	}

	err = n.OptionRecursive(options...)
	if err != nil {
		return nil, err
	}

	result := &Binder[T]{
		isPtr:     ptrOk,
		binder:    b,
		node:      n,
		encoder:   Encoder,
		component: component,
		//DecoderT: decoder,
	}
	result.WrapEncoder = encoder.WrapEncoder[T]{
		ComposeEncoderT: result,
	}
	return result, err
}

func (this *Binder[T]) Schema() node.Node {

	return this.binder
}

func (this *Binder[T]) ContentTypes() []contenttype.MediaType {

	return this.encoder.ContentTypes()

}

func (this *Binder[T]) Component() component.Component {

	return this.component

}

func (this *Binder[T]) EncodeT(p encoder.Parameter[T]) error {

	p.Writer.Header().Set("Content-Type", p.ContentType.String())

	if this.isPtr {

		us := unsafe.Pointer(reflect.ValueOf(p.Data).Pointer())

		converted := reflect.NewAt(this.node.Type(), us).Interface()

		param := encoder.ParameterWithData[T, any](p, converted)
		err := this.encoder.EncodeT(param)
		if err != nil {
			return err
		}
		return nil

	} else {
		// TODO FIX
		return errors2.New("only pointer types are supported")
	}

}
