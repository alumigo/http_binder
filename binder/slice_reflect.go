package binder

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	//"github.com/aeralia/value/schema"
)

type SliceReflect struct {
	*node.Slice
	item Bind

	validators
	conversions

	ComposeExecution
}

func NewSliceReflect(n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Slice)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(asserted.Element())
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &SliceReflect{
		Slice: asserted,
		item:  bind,
	}

	return result, true, nil

}

func (this *SliceReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversions.AddConversions(conversions)
	this.conversions = slices.Clip(conversion.FilterType(this.conversions, this.Create()))
}

func (this *SliceReflect) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *SliceReflect) ConcreteNode() node.Node {

	return this
}

func (this *SliceReflect) Element() node.Node {

	return this.item
}

func (this *SliceReflect) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	return this.item.OptionRecursive(options...)
}

func (this *SliceReflect) SetIterator(dest reflect.Value, value container.Get) (bool, error) {

	sourceKeyValue, srcOk := value.(container.MapGet)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, value, nil)
	}

	destElement := dest.Elem()
	targetLen := destElement.Len()

	closureArg := struct {
		errs   errors.Map
		isSet  bool
		values []reflect.Value
	}{
		errs: errors.Map{},
	}

	sourceKeyValue.Iterate(func(k any, v any) bool {

		//var i int
		i, ok := k.(int)
		if !ok {
			//closureArg.errs = append(closureArg.errs, errors.NewWithKey(k, errors.NewTypeFromValue(i, k, nil)))
			closureArg.errs[k] = errors.NewTypeFromValue(i, k, nil)
			return true
		}

		var item container.Get
		item, ok = v.(container.Get)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(item, v, nil)
			return true
		}

		//var val any
		var err error
		exists := targetLen > i
		if exists {

			rValues := destElement.Index(i)
			ok, err = this.item.Set(rValues.Addr().Interface(), item)
			closureArg.values = append(closureArg.values, rValues)

		} else {

			rValue := reflect.New(this.Slice.Element().Type())
			ok, err = this.item.Set(rValue.Interface(), item)
			closureArg.values = append(closureArg.values, rValue.Elem())
		}

		if err != nil {
			closureArg.errs[i] = err
			return true
		}
		if !ok {
			return true
		}

		closureArg.isSet = true
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, closureArg.errs
	}

	if closureArg.isSet {

		slice := reflect.MakeSlice(this.Slice.Type(), 0, len(closureArg.values))
		slice = reflect.Append(destElement, closureArg.values...)
		dest.Elem().Set(slice)
	}

	err := this.Validate(dest.Elem().Interface())
	if err != nil {
		return false, err
	}

	return closureArg.isSet, nil
}

func (this *SliceReflect) SetConverted(rv reflect.Value, value container.Get) (bool, error) {

	result, ok, err := this.Convert(value.Get())
	if err != nil {
		return false, err
	}
	if !ok {
		return this.SetIterator(rv, value)
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	rv.Elem().Set(reflect.ValueOf(result))
	return true, nil
}

func (this *SliceReflect) Set(target any, value container.Get) (bool, error) {

	rv := reflect.ValueOf(target)

	if len(this.conversions) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetIterator(rv, value)
}

func (this *SliceReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

func (this *SliceReflect) Validate(target any) error {

	if len(this.validators) == 0 {
		return nil
	}

	return this.validators.Validate(target)
}
