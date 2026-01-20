package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/validator/validator"

	"github.com/aeralia/value/container"
)

type Map[Key comparable, Value any] struct {
	ComposeConversion[map[Key]Value]
	ComposeValidator[map[Key]Value]
	ComposeDefault[map[Key]Value]
	ComposeKey[map[Key]Value]

	key   BinderT[Key]
	value BinderT[Value]

	convertedValidator validator.ValidatorsT[map[Key]Value]
}

func NewMapPrimitive[Key PrimitiveType, Value PrimitiveType](
	opts ...Option[map[Key]Value],
) BinderT[map[Key]Value] {

	return NewMap[Key, Value](
		NewPrimitive[Key](),
		NewPrimitive[Value](),
		opts...,
	)
}

func NewMap[Key comparable, Value any](
	key BinderT[Key],
	value BinderT[Value],
	opts ...Option[map[Key]Value],
) BinderT[map[Key]Value] {

	this := &Map[Key, Value]{
		value: value,
		key:   key,
	}

	//result := NewWrapBase[map[Key]Value](this)

	Options[map[Key]Value](opts).Apply(this)

	keyValidator := key.GetValidator()
	if keyValidator != nil {
		this.convertedValidator = append(this.convertedValidator, validator.NewMapKey[Key, Value](validator.ValidatorsT[Key](keyValidator)))
	}
	valueValidator := value.GetValidator()
	if valueValidator != nil {
		this.convertedValidator = append(this.convertedValidator, validator.NewMapItem[Key, Value](validator.ValidatorsT[Value](valueValidator)))
	}

	return this

}

func (this *Map[Key, Value]) ModifyConvertibleRecursive(modifier func([]conversion.Conversion) []conversion.Conversion) {

	this.ComposeConversion.ModifyConvertibleRecursive(modifier)
	this.value.ModifyConvertibleRecursive(modifier)
	this.key.ModifyConvertibleRecursive(modifier)
}

func (this *Map[Key, Value]) SetConverted(target *map[Key]Value, v container.Getter) (ok bool, err error) {

	var result map[Key]Value

	result, ok, err = this.ComposeConversion.conversion.ConvertT(v.Get())
	if err != nil {
		return false, err
	}
	if ok {

		if this.convertedValidator != nil {

			err = this.convertedValidator.ValidateT(result)
			if err != nil {
				return false, err
			}
		}

		*target = result

		return true, nil
	}

	// fall back to iterator
	return this.SetIterator(target, v)
}

func (this *Map[Key, Value]) ForParameter(param parameter.Parameter) (Setter, bool) {

	key, ok := this.ComposeKey.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.ComposeKey = key
	return &self, true
}

func (this *Map[Key, Value]) SetIterator(target *map[Key]Value, source container.Getter) (isSet bool, err error) {

	values := *target

	if values == nil {
		values = make(map[Key]Value)
	}

	sourceKeyValue, ok := source.(container.KeyValueGetter)
	if !ok {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	var errs []error
	var key Key
	var val Value

	sourceKeyValue.Iterate(func(k any, value container.Getter) bool {

		{
			ok, err = this.key.Set(&key, container.NewValue(k))
			if err != nil {
				errs = append(errs, errors.NewWithKey([]any{key}, err))
				return true
			}
			if !ok {
				return true
			}
		}

		val, _ = values[key]

		{
			ok, err = this.value.Set(&val, value)
			if err != nil {
				errs = append(errs, errors.NewWithKey([]any{key}, err))
				return true
			}
			if !ok {
				return true
			}
		}

		isSet = true
		values[key] = val
		return true
	})

	if len(errs) > 0 {
		return false, errors.NewErrors(errs)
	}

	err = this.Validate(values)
	if err != nil {
		return false, err
	}

	*target = values

	return isSet, nil
}

func (this *Map[Key, Value]) SetIterator2(target *map[Key]Value, source container.Getter) (isSet bool, err error) {

	values := *target

	if values == nil {
		values = make(map[Key]Value)
	}

	sourceKeyValue, ok := source.(container.KeyValueGetter)
	if !ok {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	var errs []error
	for k, value := range sourceKeyValue.Iterate {

		var key Key

		{
			ok, err = this.key.Set(&key, container.NewValue(k))
			if err != nil {
				errs = append(errs, errors.NewWithKey([]any{key}, err))
				continue
			}
			if !ok {
				continue
			}
		}

		val, _ := values[key]

		{
			ok, err = this.value.Set(&val, value)
			if err != nil {
				errs = append(errs, errors.NewWithKey([]any{key}, err))
				continue
			}
			if !ok {
				continue
			}
		}

		isSet = true
		values[key] = val

	}

	if len(errs) > 0 {
		return false, errors.NewErrors(errs)
	}

	err = this.Validate(values)
	if err != nil {
		return false, err
	}

	*target = values

	return isSet, nil
}

func (this *Map[Key, Value]) SetValue(target *map[Key]Value, source container.Getter) (bool, error) {

	if len(this.conversion) > 0 {

		return this.SetConverted(target, source)
	}

	return this.SetIterator(target, source)
}

func (this *Map[Key, Value]) SetT(target *map[Key]Value, source container.Getter) (ok bool, err error) {

	return this.ComposeKey.SetTo(target, source, this.SetValue)
}

func (this *Map[Key, Value]) SetDefaultT(target *map[Key]Value) (bool, error) {

	if this.defaults != nil && !this.defaults.IsEmpty() {

		*target = this.defaults.TypedGet()

		return true, nil
	}

	return false, nil
}

func (this *Map[Key, Value]) Set(target any, source container.Getter) (ok bool, err error) {

	return SetTyped[map[Key]Value](this, target, source)
}

func (this *Map[Key, Value]) SetDefault(target any) (bool, error) {

	return SetDefaultTyped[map[Key]Value](this, target)
}
