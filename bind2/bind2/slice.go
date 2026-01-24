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
	conversion.ConversionsT[[]T]
	ComposeExecution
}

func NewSlice[T any](n node.Node /*, options []Option*/) (Bind, bool, error) {

	slice, ok := n.(*node.Slice)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(slice.Element() /*, options*/)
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
	//return result, true, result.ApplyOption(options)

}

//func (this *Slice) AddValidators([]validator.Validator) {
//
//	this.conversion.A
//}

func (this *Slice[T]) ApplyOption(options ...Option) error {

	return Options(options).Apply(this, nil)
}

//func (this *Slice[T]) AddConversions(conversions []conversion.Conversion) {
//
//	this.conversion.AddConversions(conversions)
//	//this.conversion = slices.Clip(conversion.FilterConvertible(this.conversion, this.Element().Create()))
//}

//func (this *Slice[T]) AddConversionsNested(conversions []conversion.Conversion) {
//
//	this.AddConversions(conversions)
//	this.item.AddConversionsNested(conversions)
//}

func (this *Slice[T]) ApplyOptionsRecursively(options ...Option) error {

	err := this.ApplyOption(options...)
	if err != nil {
		return err
	}

	return this.item.ApplyOptionsRecursively(options...)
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
//	var settable bool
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
//		ok, err = this.item.SetIterator(&rValue, item)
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
//		settable = true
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

//func (this *Slice[T]) SetIterator(rv reflect.Value, value container.Getter) (bool, error) {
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

	return this.SetT(rv.(*[]T), value)
}

func (this *Slice[T]) SetT(slice *[]T, value container.Getter) (bool, error) {

	if len(this.ConversionsT) > 0 {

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

	//var errs []error

	sourceKeyValue, srcOk := source.(container.KeyValueGetter)
	if !srcOk {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs   []error
		values []Field
	}{
		values: *target,
	}

	currentLength := len(closureArg.values)

	sourceKeyValue.Iterate(func(k any, item container.Getter) bool {

		i, ok := k.(int)
		if !ok {
			closureArg.errs = append(closureArg.errs,
				errors.NewWithKey([]any{k}, errors.NewTypeFromValue(i, k, nil)),
			)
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
			closureArg.errs = append(closureArg.errs, errors.NewWithKey([]any{i}, err))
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

		//closureArg.settable = true
		return true
	})

	if len(closureArg.errs) > 0 {

		return false, errors.NewErrors(closureArg.errs)
	}

	err := this.ValidatorsT.ValidateT(closureArg.values)
	if err != nil {
		return false, err
	}

	if currentLength != len(closureArg.values) {
		*target = closureArg.values
		return true, nil
	}

	return false, nil
}

func (this *Slice[T]) SetConverted(target *[]T, v container.Getter) (ok bool, err error) {

	var result []T

	result, ok, err = this.ConvertT(v.Get())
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
