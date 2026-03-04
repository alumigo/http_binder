package binder

import (
	"unsafe"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	errors2 "github.com/aeralia/value/errors"
)

type Slice[S ~[]E, E any] struct {
	*node.Slice
	item BindT[E]

	//ComposeBaseT[[]E]
	validatorsT[[]E]
	conversionsT[[]E]

	ComposeExecution
}

func NewSlice[S ~[]E, E any](n node.Node) (Bind, bool, error) {

	slice, ok := n.(*node.Slice)
	if !ok {
		return nil, false, nil
	}

	element, ok1, err := Auto(slice.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	//var A E
	//_ = A

	assert, ok := element.(BindT[E])
	if !ok {
		return nil, false, nil
	}

	result := &Slice[S, E]{
		Slice: slice,
		item:  assert,
	}

	return result, true, nil

}

func (this *Slice[S, E]) Element() node.Node {

	return this.item
}

func (this *Slice[S, E]) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *Slice[S, E]) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	return this.item.OptionRecursive(options...)
}

func (this *Slice[S, E]) ConcreteNode() node.Node {

	return this
}

func (this *Slice[S, E]) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

func (this *Slice[S, E]) Set(rv any, value container.Get) (bool, error) {

	mainType, ok := rv.(*S)
	if ok {

		ptr := unsafe.Pointer(mainType)
		return this.SetT((*[]E)(ptr), value)
	}

	return this.SetT(rv.(*[]E), value)

}

func (this *Slice[S, E]) SetT(slice *[]E, value container.Get) (bool, error) {

	if len(this.conversionsT) > 0 {

		return this.SetConverted(slice, value)
	}

	return this.SetIterator(slice, value)
}

func (this *Slice[S, E]) SetIterator(target *[]E, source container.Get) (bool, error) {

	sourceKeyValue, srcOk := source.(container.MapGet)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs   errors.Map
		values []E
		isSet  bool
	}{
		errs:   errors.Map{},
		values: *target,
	}

	currentLength := len(closureArg.values)

	sourceKeyValue.Iterate(func(k any, v any) bool {

		i, ok := k.(int)
		if !ok {
			//closureArg.errs = append(closureArg.errs,
			//	errors.NewWithKey(k, errors.NewTypeFromValue(i, k, nil)),
			//)
			closureArg.errs[k] = errors2.NewInvalidKey(errors.NewTypeFromValue(i, k, nil))
			return true
		}

		var item container.Get
		item, ok = v.(container.Get)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(item, v, nil)
			return true
		}

		var val E

		exists := currentLength > i
		if exists {
			val = closureArg.values[i]
		}

		var err error
		ok, err = this.item.SetT(&val, item)
		if err != nil {
			//closureArg.errs = append(closureArg.errs, errors.NewWithKey(i, err))
			closureArg.errs[k] = err

			return true
		}
		if !ok {
			return true
		}

		if exists {
			closureArg.values[i] = val
		} else {
			closureArg.values = append(closureArg.values, val)
		}

		closureArg.isSet = true

		return true
	})

	if len(closureArg.errs) > 0 {

		//return false, errors.NewErrors(closureArg.errs)
		return false, closureArg.errs
	}

	err := this.ValidateT(closureArg.values)
	if err != nil {
		return false, err
	}

	//if currentLength != len(closureArg.values) {
	if closureArg.isSet {
		*target = closureArg.values
	}
	return closureArg.isSet, nil
	//}

	//return false, nil
}

func (this *Slice[S, E]) SetConverted(target *[]E, v container.Get) (ok bool, err error) {

	var result S

	result, ok, err = this.ConvertT(v.Get())
	if err != nil {
		return false, err
	}

	if !ok {

		// fall back to iterator
		return this.SetIterator(target, v)
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	*target = result

	return true, nil
}

//func (this *Slice[T]) Schema() schema.Schema {
//
//	//s := this.Slice.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//element := this.item.Schema()
//	//s.Element = &element
//	//
//	//return s
//
//	return schema.Schema{}
//}
