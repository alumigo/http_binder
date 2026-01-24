package bind2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Map[K comparable, V any] struct {
	*node.Map
	key  BindT[K]
	item BindT[V]

	validator.ValidatorsT[map[K]V]
	conversion.ConversionsT[map[K]V]
	ComposeExecution
}

func (this *Map[K, V]) AddPreExecution(fn ...OptionExecutionEvent) {
	//TODO implement me
	panic("implement me")
}

func NewMap[K comparable, V any](n node.Node /*, options []Option*/) (Bind, bool, error) {

	asserted, ok := n.(*node.Map)
	if !ok {
		return nil, false, nil
	}

	m := &Map[K, V]{
		Map: asserted,
	}

	var err error
	var bind Bind

	{
		bind, ok, err = Auto(asserted.Key() /*, options*/)
		if !ok || err != nil {
			return nil, ok, err
		}
		m.key, ok = bind.(BindT[K])
		if !ok {
			return nil, false, nil
		}
	}

	{
		bind, ok, err = Auto(asserted.Element() /*, options*/)
		if !ok || err != nil {
			return nil, ok, err
		}
		m.item, ok = bind.(BindT[V])
		if !ok {
			return nil, false, nil
		}
	}

	//return m, true, m.ApplyOption(options)
	return m, true, nil

}

//func (this *MapReflect) AddValidators([]validator.Validator) {
//
//	this.conversion.A
//}

func (this *Map[K, V]) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

//func (this *Map[K, V]) AddConversions(conversions []conversion.Conversion) {
//
//	this.conversion.AddConversions(conversions)
//	this.conversion = slices.Clip(conversion.FilterType(this.conversion, this.Element().Create()))
//}

func (this *Map[K, V]) ApplyOptionsRecursively(options ...Option) error {

	err := this.ApplyOption(options...)
	if err != nil {
		return err
	}

	err = this.key.ApplyOptionsRecursively(options...)
	if err != nil {
		return err
	}

	return this.item.ApplyOptionsRecursively(options...)
}

//func (this *Map[K, V]) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//	this.item.AddConversionsNested(conversions)
//}

func (this *Map[K, V]) SetConverted(target *map[K]V, v container.Getter) (ok bool, err error) {

	var result map[K]V

	result, ok, err = this.ConvertT(v.Get())
	if err != nil {
		return false, err
	}
	if ok {

		//if this.convertedValidator != nil {
		//
		//	err = this.convertedValidator.ValidateT(result)
		//	if err != nil {
		//		return false, err
		//	}
		//}

		*target = result

		return true, nil
	}

	// fall back to iterator
	return this.SetIterator(target, v)
}

func (this *Map[K, V]) SetIterator(target *map[K]V, source container.Getter) (bool, error) {

	sourceKeyValue, ok1 := source.(container.KeyValueGetter)
	if !ok1 {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs   []error
		values map[K]V
		//settable  bool
	}{}

	closureArg.values = *target

	if closureArg.values == nil {
		closureArg.values = make(map[K]V)
	}

	currentLength := len(closureArg.values)

	sourceKeyValue.Iterate(func(k any, value container.Getter) bool {

		var key K

		ok, err := this.key.Set(&key, container.NewValue(k))
		if err != nil {
			closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{key}, err))
			return true
		}
		if !ok {
			return true
		}

		val, _ := closureArg.values[key]

		ok, err = this.item.Set(&val, value)
		if err != nil {
			closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{key}, err))
			return true
		}
		if !ok {
			return true
		}

		//closureArg.settable = true
		closureArg.values[key] = val
		return true
	})

	if len(closureArg.errs) > 0 {
		return false, errors.NewErrors(closureArg.errs)
	}

	err := this.Validate(closureArg.values)
	if err != nil {
		return false, err
	}

	if currentLength != len(closureArg.values) {

		*target = closureArg.values
		return true, nil
	}

	return false, nil
}

//func (this *Map[K, V]) SetIterator(rv reflect.Value, value container.Getter) (bool, error) {
//
//	return this.Set(rv.Interface(), value)
//
//}

func (this *Map[K, V]) Set(target any, value container.Getter) (bool, error) {

	return this.SetT(target.(*map[K]V), value)
}

func (this *Map[K, V]) SetT(target *map[K]V, value container.Getter) (bool, error) {

	if len(this.ConversionsT) > 0 {

		return this.SetConverted(target, value)
	}

	return this.SetIterator(target, value)
}

func (this *Map[K, V]) IsSettable(value any) bool {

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
