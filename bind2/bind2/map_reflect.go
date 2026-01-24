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

type MapReflect struct {
	*node.Map
	key  Bind
	item Bind

	validator.Validators
	conversion conversion.Conversions
	ComposeExecution
}

func NewMapReflect(n node.Node /*, options []Option*/) (Bind, bool, error) {

	asserted, ok := n.(*node.Map)
	if !ok {
		return nil, false, nil
	}

	m := &MapReflect{
		Map: asserted,
	}

	var err error

	m.item, ok, err = Auto(asserted.Element() /*, options*/)
	if !ok || err != nil {
		return nil, ok, err
	}

	m.key, ok, err = Auto(asserted.Key() /*, options*/)
	if !ok || err != nil {
		return nil, ok, err
	}

	return m, true, nil
	//return m, true, m.ApplyOption(options)

}

//func (this *MapReflect) AddValidators([]validator.Validator) {
//
//	this.conversion.A
//}

func (this *MapReflect) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

func (this *MapReflect) AddConversions(conversions []conversion.Conversion) {

	this.conversion.AddConversions(conversions)
	this.conversion = slices.Clip(conversion.FilterType(this.conversion, this.Element().Create()))
}

//func (this *MapReflect) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//	this.item.AddConversionsNested(conversions)
//}

func (this *MapReflect) ApplyOptionsRecursively(options ...Option) error {

	err := this.ApplyOption(options...)
	if err != nil {
		return err
	}

	err = this.item.ApplyOptionsRecursively(options...)
	if err != nil {
		return err
	}

	return this.key.ApplyOptionsRecursively(options...)
}

func (this *MapReflect) SetIteratorReflect(dest reflect.Value, source container.Getter) (bool, error) {

	values := dest.Elem()

	if values.IsNil() {
		values = reflect.MakeMap(this.Map.Type())
	}

	sourceKeyValue, ok := source.(container.KeyValueGetter)
	if !ok {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	//var errs []error
	//var key Key
	//var val Value
	//var settable bool
	closureArg := struct {
		errs  []error
		isSet bool
	}{}

	sourceKeyValue.Iterate(func(k any, value container.Getter) bool {

		var err error
		key := reflect.New(this.key.Type())

		{
			ok, err = this.key.Set(key.Interface(), container.NewValue(k))
			if err != nil {
				closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{key}, err))
				return true
			}
			if !ok {
				return true
			}
		}

		ptrValue := reflect.New(this.item.Type())
		val := values.MapIndex(key.Elem())
		if val.IsValid() {
			ptrValue.Elem().Set(val)
		}

		{
			ok, err = this.item.Set(ptrValue.Interface(), value)
			if err != nil {
				closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{key}, err))
				return true
			}
			if !ok {
				return true
			}
		}

		closureArg.isSet = true
		values.SetMapIndex(key.Elem(), ptrValue.Elem())
		return true
	})

	if len(closureArg.errs) > 0 {
		return false, errors.NewErrors(closureArg.errs)
	}

	err := this.Validate(values)
	if err != nil {
		return false, err
	}

	//*target = values
	dest.Elem().Set(values)

	return closureArg.isSet, nil
}

func (this *MapReflect) SetConvertedReflect(rv reflect.Value, value container.Getter) (bool, error) {

	result, ok, err := this.conversion.Convert(value.Get())
	if err != nil {
		return false, err
	}
	if !ok {
		return this.SetIteratorReflect(rv, value)
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	rv.Set(reflect.ValueOf(result))
	return true, nil
}

//func (this *MapReflect) SetIterator(rv reflect.Value, value container.Getter) (bool, error) {
//
//	if len(this.conversion) > 0 {
//
//		return this.SetConverted(rv, value)
//	}
//
//	return this.SetIterator(rv, value)
//
//}

func (this *MapReflect) Set(target any, value container.Getter) (bool, error) {

	rv := reflect.ValueOf(target)

	if len(this.conversion) > 0 {

		return this.SetConvertedReflect(rv, value)
	}

	return this.SetIteratorReflect(rv, value)

}

func (this *MapReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

//func (this *MapReflect) SetIterator(dest any, value container.Getter) (bool, error) {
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
//func (this *MapReflect) SetConverted(rv any, value container.Getter) (bool, error) {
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
