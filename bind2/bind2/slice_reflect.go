package bind2

import (
	"reflect"
	"slices"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type SliceReflect struct {
	*node.Slice
	item Bind

	validator.Validators
	conversion conversion.Conversions
	ComposeExecution
}

func NewSliceObject(n node.Node /*, options []Option*/) (Bind, bool, error) {

	asserted, ok := n.(*node.Slice)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(asserted.Element() /*, options*/)
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	result := &SliceReflect{
		Slice: asserted,
		item:  bind,
	}

	return result, true, nil
	//return result, true, result.ApplyOption(options)

}

// func (this *SliceReflect) AddValidators([]validator.Validator) {
//
//		this.conversion.A
//	}
func (this *SliceReflect) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

func (this *SliceReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversion.AddConversions(conversions)
	this.conversion = slices.Clip(conversion.FilterType(this.conversion, this.Element().Create()))
}

func (this *SliceReflect) ApplyOptionsRecursively(options ...Option) error {

	err := this.ApplyOption(options...)
	if err != nil {
		return err
	}

	return this.item.ApplyOptionsRecursively(options...)
}

//func (this *SliceReflect) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//	this.item.AddConversionsNested(conversions)
//}

func (this *SliceReflect) SetIterator(dest reflect.Value, value container.Getter) (bool, error) {

	sourceKeyValue, srcOk := value.(container.KeyValueGetter)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, value, nil)
	}

	destElement := dest.Elem()
	targetLen := destElement.Len()

	closureArg := struct {
		errs   []error
		isSet  bool
		values []reflect.Value
	}{}

	sourceKeyValue.Iterate(func(k any, item container.Getter) bool {

		//var i int
		i, ok := k.(int)
		if !ok {
			closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{k}, errors.NewTypeFromValue(i, k, nil)))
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
			closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{i}, err))
			return true
		}
		if !ok {
			return true
		}

		closureArg.isSet = true
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, errors.NewErrors(closureArg.errs)
	}

	err := this.Validate(dest.Interface())
	if err != nil {
		return false, err
	}

	if closureArg.isSet {

		slice := reflect.MakeSlice(this.Slice.Type(), 0, len(closureArg.values))
		slice = reflect.Append(destElement, closureArg.values...)
		dest.Elem().Set(slice)
	}

	return closureArg.isSet, nil
}

func (this *SliceReflect) SetConverted(rv reflect.Value, value container.Getter) (bool, error) {

	result, ok, err := this.conversion.Convert(value.Get())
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

	rv.Set(reflect.ValueOf(result))
	return true, nil
}

//func (this *SliceReflect) SetIterator(rv reflect.Value, value container.Getter) (bool, error) {
//
//	if len(this.conversion) > 0 {
//
//		return this.SetConverted(rv, value)
//	}
//
//	return this.SetIterator(rv, value)
//
//}

func (this *SliceReflect) Set(target any, value container.Getter) (bool, error) {

	rv := reflect.ValueOf(target)

	//return this.SetIterator(rv, value)

	if len(this.conversion) > 0 {

		return this.SetConverted(rv, value)
	}

	return this.SetIterator(rv, value)
}

func (this *SliceReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

//func (this *SliceReflect) SetIterator(dest any, value container.Getter) (bool, error) {
//
//	sourceKeyValue, ok := value.(container.KeyValueGetter)
//	if !ok {
//		return false, errors.NewTypeFromValue(sourceKeyValue, value, nil)
//	}
//
//	destRv := reflect.ValueOf(dest)
//	destElement := destRv.Elem()
//
//	targetLen := destElement.Len()
//	values := make([]reflect.Value, 0, 4)
//
//	var errs []error
//	var i int
//	var settable bool
//	var rValue reflect.Value
//
//	sourceKeyValue.Iterate(func(k any, item container.Getter) bool {
//
//		i, ok = k.(int)
//		if !ok {
//			errs = append(errs, errors.NewWithKey([]any{k}, errors.NewTypeFromValue(i, k, nil)))
//			return true
//		}
//
//		//var val any
//		exists := targetLen > i
//		if exists {
//
//			rValue = destElement.Index(i)
//			//val = add.Addr().Interface()
//			values = append(values, rValue)
//
//		} else {
//
//			rVal := reflect.New(this.Slice.Element().Type())
//			rValue = rVal.Elem()
//			//val = rElement.Addr().Interface()
//			values = append(values, rValue)
//		}
//
//		var err error
//		ok, err = this.item.Set(rValue.Addr().Interface(), item)
//		if err != nil {
//			errs = append(errs, errors.NewWithKey([]any{i}, err))
//			return true
//		}
//
//		if !ok {
//			return true
//		}
//
//		//if exists {
//		//	//val.Set(val)
//		//} else {
//		//	//destElement = reflect.Append(destElement, val)
//		//}
//
//		settable = true
//		return true
//	})
//
//	if len(errs) > 0 {
//
//		return false, errors.NewErrors(errs)
//	}
//
//	err := this.Validate(destElement.Interface())
//	if err != nil {
//		return false, err
//	}
//
//	if settable {
//
//		slice := reflect.MakeSlice(this.Slice.Type(), 0, len(values))
//		slice = reflect.Append(slice, values...)
//		destRv.Elem().Set(slice)
//	}
//
//	return settable, nil
//}
//
//func (this *SliceReflect) SetConverted(rv any, value container.Getter) (bool, error) {
//
//	result, ok, err := this.conversion.Convert(value.Get())
//	if err != nil {
//		return false, err
//	}
//	if !ok {
//		return this.SetIterator(rv, value)
//	}
//
//	err = this.Validate(result)
//	if err != nil {
//		return false, err
//	}
//
//	reflect.ValueOf(rv).Elem().Set(reflect.ValueOf(result))
//	return true, nil
//}
