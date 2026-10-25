package encoder

import (
	errors2 "errors"
	"reflect"
	"time"
	"unsafe"

	"github.com/alumigo/binder"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/helper"
	"github.com/elnormous/contenttype"
)

type Binder[T any] struct {
	binder binder.Bind
	node   schema.Schema
	isPtr  bool
	encoder.ComposeFromTyped[T]
	encoder.ComposeIterateSelf[T]
	encoder.ComposeIterateFromTyped[T]

	encoder   encoder.Encoder[any]
	component component.Component
}

func NewBinder[T any](
	component component.Component,
	tags map[string]string,
	Encoder encoder.Encoder[any],
	options ...schema.Traverser,
) (*Binder[T], error) {

	var t T
	b, ok, err := binder.AutoFromReflection(reflect.TypeOf(t), schema.TraverseRecursive(schema.Traverses(options...)))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors2.New("cannot create binder for type T")
	}

	skips := []reflect.Type{
		reflect.TypeOf(time.Time{}),
	}

	n := b.FieldModify(skips, helper.ReplaceTag(tags))
	ptr, ptrOk := n.(*schema.Pointer)
	if ptrOk {

		n = ptr.Element()
		_, ptrPtrOk := n.(*schema.Pointer)
		if ptrPtrOk {
			return nil, errors2.New("encoder does not support pointer to pointer")
		}
	}

	err = n.Traverse(schema.Traverses(options...))
	if err != nil {
		return nil, err
	}

	result := &Binder[T]{
		isPtr:     ptrOk,
		binder:    b,
		node:      n,
		encoder:   Encoder,
		component: component,
	}
	result.ComposeFromTyped.Encoder = result
	result.ComposeIterateSelf.Encoder = result
	result.ComposeIterateFromTyped.Encoder = result
	return result, err
}

func (this *Binder[T]) Schema() schema.Schema {

	return this.binder
}

func (this *Binder[T]) ContentTypes() []contenttype.MediaType {

	return this.encoder.ContentTypes()

}

func (this *Binder[T]) Components() []component.Component {

	return []component.Component{this.component}
}

func (this *Binder[T]) Encode(p encoder.Parameter[T]) error {

	p.Writer.Header().Set("Content-Type", p.ContentType.String())

	if this.isPtr {

		us := unsafe.Pointer(reflect.ValueOf(p.Data).Pointer())

		converted := reflect.NewAt(this.node.Type(), us).Interface()

		param := encoder.ParameterWithData[T, any](p, converted)
		err := this.encoder.Encode(param)
		if err != nil {
			return err
		}
		return nil

	} else {
		// TODO FIX
		return errors2.New("only pointer types are supported")
	}

}
