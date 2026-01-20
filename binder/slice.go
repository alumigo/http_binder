package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/parameter"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Slice[Field any] struct {
	ComposeConversion[[]Field]
	ComposeValidator[[]Field]
	ComposeDefault[[]Field]
	ComposeKey[[]Field]

	item BinderT[Field]
}

func NewSlice[Field any](
	item BinderT[Field],
	opts ...Option[[]Field],
) BinderT[[]Field] {

	this := &Slice[Field]{
		item: item,
	}
	//result := NewWrapBase[[]Field](this)

	Options[[]Field](opts).Apply(this)

	return this

}

func (this *Slice[Field]) ModifyConvertibleRecursive(modifier func([]conversion.Conversion) []conversion.Conversion) {

	this.ComposeConversion.ModifyConvertibleRecursive(modifier)
	this.item.ModifyConvertibleRecursive(modifier)
}

func (this *Slice[Field]) ForParameter(param parameter.Parameter) (Setter, bool) {

	key, ok := this.ComposeKey.ForParameter(param)
	if !ok {
		return nil, false
	}

	self := *this
	self.ComposeKey = key
	return &self, true
}

func (this *Slice[Field]) SetConverted(target *[]Field, v container.Getter) (ok bool, err error) {

	var result []Field

	result, ok, err = this.conversion.ConvertT(v.Get())
	if err != nil {
		return false, err
	}

	if !ok {

		// fall back to iterator
		return this.SetIterator(target, v)
	}

	itemValidator := this.item.GetValidator()
	if itemValidator != nil {
		err = validator.NewSliceItem(validator.ValidatorsT[Field](itemValidator)).ValidateT(result)
		if err != nil {
			return false, err
		}
	}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}

	*target = result

	return true, nil

}

func (this *Slice[Field]) SetIterator(target *[]Field, source container.Getter) (isSet bool, err error) {

	values := *target
	targetLen := len(values)

	var errs []error

	sourceKeyValue, ok := source.(container.KeyValueGetter)
	if !ok {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	var val Field
	var i int

	sourceKeyValue.Iterate(func(k any, item container.Getter) bool {

		i, ok = k.(int)
		if !ok {
			errs = append(errs, errors.NewWithKey([]any{k}, errors.NewTypeFromValue(i, k, nil)))
			return true
		}

		exists := targetLen > i
		if exists {
			val = values[i]
		}

		ok, err = this.item.Set(&val, item)
		if err != nil {
			errs = append(errs, errors.NewWithKey([]any{i}, err))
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

		isSet = true
		return true
	})

	if len(errs) > 0 {

		return false, errors.NewErrors(errs)
	}

	err = this.validator.ValidateT(values)
	if err != nil {
		return false, err
	}

	if isSet {
		*target = values
	}

	return isSet, nil
}

func (this *Slice[Field]) SetIterator2(target *[]Field, v container.Getter) (isSet bool, err error) {

	values := *target
	targetLen := len(values)

	var errs []error
	for i := 0; true; i++ {

		var val Field
		var item container.Getter
		var ok bool

		keys := []any{i}

		exists := targetLen > i
		if exists {
			val = values[i]
		}

		item, ok, err = container.GetPath(v, keys)
		if err != nil {
			errs = append(errs, errors.NewWithKey(keys, err))
			continue
		}
		if !ok {
			break
		}

		ok, err = this.item.Set(&val, item)
		if err != nil {
			errs = append(errs, errors.NewWithKey(keys, err))
			continue
		}
		if !ok {
			break
		}

		if exists {

			values[i] = val

		} else {

			values = append(values, val)
		}

		isSet = true
	}

	if len(errs) > 0 {
		return false, errors.NewErrors(errs)
	}

	err = this.validator.ValidateT(values)
	if err != nil {
		return false, err
	}

	if isSet {
		*target = values
	}

	return isSet, nil
}

func (this *Slice[Field]) SetValue(target *[]Field, source container.Getter) (ok bool, err error) {

	if len(this.conversion) > 0 {

		return this.SetConverted(target, source)
	}

	return this.SetIterator(target, source)
}

func (this *Slice[Field]) SetT(target *[]Field, source container.Getter) (ok bool, err error) {

	return this.ComposeKey.SetTo(target, source, this.SetValue)
}

func (this *Slice[Field]) SetDefaultT(target *[]Field) (bool, error) {

	if this.defaults != nil && !this.defaults.IsEmpty() {

		*target = this.defaults.TypedGet()
		return true, nil
	}

	return false, nil
}

func (this *Slice[Field]) Set(target any, source container.Getter) (ok bool, err error) {

	return SetTyped[[]Field](this, target, source)
}

func (this *Slice[Field]) SetDefault(target any) (bool, error) {

	return SetDefaultTyped[[]Field](this, target)
}
