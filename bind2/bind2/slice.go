package bind2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Slice[T any] struct {
	*node.Slice
	item BindT[T]

	validator.ValidatorsT[[]T]
	conversion conversion.ConversionsT[[]T]
}

//func newSlicePrimitive[T number.Number | bool | string | rune](slice *node.Slice, primitive *Primitive[T]) Bind {
//
//	return &Slice[T]{
//		Slice: slice,
//		item:  primitive,
//	}
//}

func NewSliceT[T any](n node.Node, tags []string) (Bind, bool, error) {

	slice, ok := n.(*node.Slice)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(slice.Element(), tags)
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	assert, ok := bind.(BindT[T])
	if !ok {
		return nil, false, nil
	}

	return &Slice[T]{
		Slice: slice,
		item:  assert,
	}, true, nil

	//switch primitive := bind.(type) {
	//case *Primitive[bool]:
	//	return newSlicePrimitive[bool](slice, primitive), true, nil
	//case *Primitive[int]:
	//	return newSlicePrimitive[int](slice, primitive), true, nil
	//case *Primitive[int8]:
	//	return newSlicePrimitive[int8](slice, primitive), true, nil
	//case *Primitive[int16]:
	//	return newSlicePrimitive[int16](slice, primitive), true, nil
	//case *Primitive[int32]:
	//	return newSlicePrimitive[int32](slice, primitive), true, nil
	//case *Primitive[int64]:
	//	return newSlicePrimitive[int64](slice, primitive), true, nil
	//case *Primitive[uint]:
	//	return newSlicePrimitive[uint](slice, primitive), true, nil
	//case *Primitive[uint8]:
	//	return newSlicePrimitive[uint8](slice, primitive), true, nil
	//case *Primitive[uint16]:
	//	return newSlicePrimitive[uint16](slice, primitive), true, nil
	//case *Primitive[uint32]:
	//	return newSlicePrimitive[uint32](slice, primitive), true, nil
	//case *Primitive[uint64]:
	//	return newSlicePrimitive[uint64](slice, primitive), true, nil
	//case *Primitive[float32]:
	//	return newSlicePrimitive[float32](slice, primitive), true, nil
	//case *Primitive[float64]:
	//	return newSlicePrimitive[float64](slice, primitive), true, nil
	//case *Primitive[string]:
	//	return newSlicePrimitive[string](slice, primitive), true, nil
	//
	//}
	//
	//return nil, false, nil

}

//func (this *Slice) AddValidators([]validator.Validator) {
//
//	this.conversion.A
//}

func (this *Slice[T]) AddConversions(conversions []conversion.Conversion) {

	this.conversion.AddConversions(conversions)
	//this.conversion = slices.Clip(conversion.FilterConvertible(this.conversion, this.Element().Create()))
}

func (this *Slice[T]) AddConversionsNested(conversions []conversion.Conversion) {

	this.AddConversions(conversions)
	this.item.AddConversionsNested(conversions)
}

//func (this *Slice[T]) SetIterator(dest *reflect.Value, value container.Getter) (bool, error) {
//
//	sourceKeyValue, ok := value.(container.KeyValueGetter)
//	if !ok {
//		return false, errors.NewTypeFromValue(sourceKeyValue, value, nil)
//	}
//
//	destRv := dest
//	destElement := destRv.Elem()
//
//	rv := dest
//
//	var errs []error
//	var i int
//	var isSet bool
//	var rValue reflect.Value
//	values := make([]reflect.Value, 0, 4)
//
//	targetLen := destElement.Len()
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
//			rValues := destElement.Index(i)
//			rValue = reflect.ValueOf(rValues.Addr().Interface())
//			//val = add.Addr().Interface()
//			values = append(values, rValues)
//
//		} else {
//
//			rVal := reflect.New(this.Slice.Element().Type())
//			rValue = rVal
//			//val = rElement.Addr().Interface()
//			values = append(values, rValue.Elem())
//		}
//
//		var err error
//		ok, err = this.item.SetReflect(&rValue, item)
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
//		//	val.Set(val)
//		//} else {
//		//	*rv = reflect.Append(*rv, val)
//		//}
//
//		isSet = true
//		return true
//	})
//
//	if len(errs) > 0 {
//
//		return false, errors.NewErrors(errs)
//	}
//
//	err := this.Validate(rv.Interface())
//	if err != nil {
//		return false, err
//	}
//
//	if isSet {
//
//		slice := reflect.MakeSlice(this.Slice.Type(), 0, len(values))
//		slice = reflect.Append(slice, values...)
//		destRv.Elem().Set(slice)
//	}
//
//	return isSet, nil
//}
//
//func (this *Slice[T]) SetConverted(rv *reflect.Value, value container.Getter) (bool, error) {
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
//	rv.Set(reflect.ValueOf(result))
//	return true, nil
//}

//func (this *Slice[T]) SetReflect(rv reflect.Value, value container.Getter) (bool, error) {
//
//	//if len(this.conversion) > 0 {
//	//
//	//	return this.SetConverted(rv, value)
//	//}
//
//	return this.Set(rv.Interface(), value)
//
//}

func (this *Slice[T]) Set(rv any, value container.Getter) (bool, error) {

	slice := rv.(*[]T)

	if len(this.conversion) > 0 {

		return this.SetConverted(slice, value)
	}

	return this.SetIterator(slice, value)
}

func (this *Slice[T]) SetT(slice *[]T, value container.Getter) (bool, error) {

	if len(this.conversion) > 0 {

		return this.SetConverted(slice, value)
	}

	return this.SetIterator(slice, value)
}

func (this *Slice[T]) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

//func (this *Slice[T]) SetIterator(dest *[]T, value container.Getter) (bool, error) {
//
//	var result []FieldReflect
//
//	result, ok, err = this.conversion.ConvertT(v.Get())
//	if err != nil {
//		return false, err
//	}
//
//	if !ok {
//
//		// fall back to iterator
//		return this.SetIterator(target, v)
//	}
//
//	itemValidator := this.item.GetValidator()
//	if itemValidator != nil {
//		err = validator.NewSliceItem(validator.ValidatorsT[FieldReflect](itemValidator)).ValidateT(result)
//		if err != nil {
//			return false, err
//		}
//	}
//
//	err = this.Validate(result)
//	if err != nil {
//		return false, err
//	}
//
//	*target = result
//
//	return true, nil
//
//}

func (this *Slice[Field]) SetIterator(target *[]Field, source container.Getter) (bool, error) {

	values := *target
	targetLen := len(values)

	//var errs []error

	sourceKeyValue, srcOk := source.(container.KeyValueGetter)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs  []error
		isSet bool
	}{}

	sourceKeyValue.Iterate(func(k any, item container.Getter) bool {

		i, ok := k.(int)
		if !ok {
			closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{k}, errors.NewTypeFromValue(i, k, nil)))
			return true
		}

		var val Field

		exists := targetLen > i
		if exists {
			val = values[i]
		}

		var err error
		ok, err = this.item.SetT(&val, item)
		if err != nil {
			closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{i}, err))
			return true
		}
		if !ok {
			return true
		}

		if exists {
			values[i] = val
		} else {
			values = append(values, val)
		}

		closureArg.isSet = true
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, errors.NewErrors(closureArg.errs)
	}

	err := this.ValidatorsT.ValidateT(values)
	if err != nil {
		return false, err
	}

	if closureArg.isSet {
		*target = values
	}

	return closureArg.isSet, nil
}

func (this *Slice[T]) SetConverted(target *[]T, v container.Getter) (ok bool, err error) {

	var result []T

	result, ok, err = this.conversion.ConvertT(v.Get())
	if err != nil {
		return false, err
	}

	if !ok {

		// fall back to iterator
		return this.SetIterator(target, v)
	}

	//itemValidator := this.item.GetValidator()
	//if itemValidator != nil {
	//	err = validator.NewSliceItem(validator.ValidatorsT[FieldReflect](itemValidator)).ValidateT(result)
	//	if err != nil {
	//		return false, err
	//	}
	//}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	*target = result

	return true, nil
}
