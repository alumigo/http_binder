package binder

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	errors2 "github.com/aeralia/value/errors"
)

type Slice[T any] struct {
	*node.Slice
	item BindT[T]

	ComposeBaseT[[]T]

	//validator.ValidatorsT[[]T]
	//conversion.ConversionsT[[]T]
	ComposeExecution
}

func NewSlice[T any](n node.Node) (Bind, bool, error) {

	slice, ok := n.(*node.Slice)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(slice.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	assert, ok := bind.(BindT[T])
	if !ok {
		return nil, false, nil
	}

	result := &Slice[T]{
		Slice: slice,
		item:  assert,
	}

	return result, true, nil

}

func (this *Slice[T]) Element() node.Node {

	return this.item
}

func (this *Slice[T]) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *Slice[T]) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	return this.item.OptionRecursive(options...)
}

func (this *Slice[T]) ConcreteNode() node.Node {

	return this
}

func (this *Slice[T]) Set(rv any, value container.Get) (bool, error) {

	return this.SetT(rv.(*[]T), value)
}

func (this *Slice[T]) SetT(slice *[]T, value container.Get) (bool, error) {

	if len(this.conversions) > 0 {

		return this.SetConverted(slice, value)
	}

	return this.SetIterator(slice, value)
}

func (this *Slice[T]) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

func (this *Slice[Field]) SetIterator(target *[]Field, source container.Get) (bool, error) {

	sourceKeyValue, srcOk := source.(container.MapGet)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs   errors.Map
		values []Field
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

		var val Field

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

		return true
	})

	if len(closureArg.errs) > 0 {

		//return false, errors.NewErrors(closureArg.errs)
		return false, closureArg.errs
	}

	err := this.validators.ValidateT(closureArg.values)
	if err != nil {
		return false, err
	}

	if currentLength != len(closureArg.values) {
		*target = closureArg.values
		return true, nil
	}

	return false, nil
}

func (this *Slice[T]) SetConverted(target *[]T, v container.Get) (ok bool, err error) {

	var result []T

	result, ok, err = this.conversions.ConvertT(v.Get())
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
