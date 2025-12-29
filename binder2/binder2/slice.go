package binder2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/errorss"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type SliceImpl[Field any] struct {
	//*ComposeOption[[]Field /*, Schema[[]Field]*/]
	value Schema[Field]
	*ComposeConversion[[]Field /*, *SliceImpl[Field]*/]
	*ComposeValidator[[]Field /*, *SliceImpl[Field]*/]
}

func Slice[Field any](schema Schema[Field], opts ...OptT[[]Field]) *SliceImpl[Field] {

	//result := &SliceImpl[Field]{
	//	value: value,
	//}
	//result.ComposeOption.returns = result

	result := &SliceImpl[Field]{
		value: schema,
		//ComposeOption: &ComposeOption[[]Field]{},
	}
	result.ComposeConversion = &ComposeConversion[[]Field /*, *SliceImpl[Field]*/]{
		//returns: result,
	}
	result.ComposeValidator = &ComposeValidator[[]Field /*, *SliceImpl[Field]*/]{
		//returns: result,
	}
	//result.OptionT(opts...)

	OptsT[[]Field](opts).Apply(result)

	return result

	//return sliceWithOption(value, &ComposeOption[[]Field /*, Schema[[]Field]*/]{})
}

//func sliceWithOption[Field any](
//	value Schema[Field],
//	option *ComposeOption[[]Field /*, Schema[[]Field]*/],
//) *SliceImpl[Field] {
//
//	result := &SliceImpl[Field]{
//		value:        value,
//		ComposeOption: option,
//	}
//	result.ComposeOption.returns = result
//
//	return result
//}

//func (this *SliceImpl[Field]) ForParameter(param parameter.Parameter) (Setter, bool) {
//
//	return this.TypedForParameter(param)
//}

func (this *SliceImpl[T]) Zero() (result []T) {

	return result
}

//func (this *SliceImpl[Field]) TypedForParameter(param parameter.Parameter) (Schema[[]Field], bool) {
//
//	schema, ok := this.value.TypedForParameter(param)
//	if !ok {
//		return nil, false
//	}
//
//	option, ok := this.ComposeOption.ForParameter(param)
//	if !ok {
//		return nil, false
//	}
//
//	return &SliceImpl[Field]{
//		value:         schema,
//		ComposeOption: option,
//	}, true
//
//}

func (this *SliceImpl[Field]) AddConvertiblesRecursive(convertibles ...conversion.Convertible) {

	this.AddConvertibles(convertibles...)
	this.value.AddConvertiblesRecursive(convertibles...)
}

func (this *SliceImpl[Field]) SetConverted(target *[]Field, v container.Getter, suffix []any) (ok bool, err error) {

	var result []Field

	//value, ok, err := this.ComposeOption.GetValue(v, suffix)
	value, ok, err := container.GetPath(v, suffix...)
	if err != nil {
		return false, err
	}
	if !ok {
		//if defaults {
		//	return b.defaults.TypedGet(), b.defaults.IsSet(), nil
		//}
		return false, nil
	}

	result, ok, err = this.ComposeConversion.Convert(value)
	if err != nil {
		return false, err
	}
	if ok {

		err = validator.NewSliceItem(this.value.GetValidators()).Validate(result)
		if err != nil {
			return false, err
		}

		*target = result

		return true, nil
	}

	// fall back to iterator
	return this.SetIterator(target, v, suffix)

}

func (this *SliceImpl[Field]) SetIterator(target *[]Field, v container.Getter, suffix []any) (ok bool, err error) {

	values := *target
	targetLen := len(values)
	isSet := false

	//v, ok, err = this.ComposeOption.GetValue(v, nil)
	//v, ok, err = container.GetPath(v, suffix...)
	//if !ok || err != nil {
	//	return
	//}

	var errs []error
	for i := 0; true; i++ {

		var val Field
		exists := targetLen > i
		if exists {
			val = (*target)[i]
		}

		v2, ok, err := container.GetPath(v, i)
		if err != nil {
			errs = append(errs, errors.NewWithKey([]any{i}, err))
			continue
		}
		if !ok {
			break
		}

		ok, err = this.value.Set(&val, v2, suffix)
		if err != nil {
			errs = append(errs, errors.NewWithKey([]any{i}, err))
			continue
			//return false, err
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
		return false, errorss.NewErrors(errs)
	}

	if isSet {
		*target = values
	}

	return isSet, nil
}

func (this *SliceImpl[Field]) TypedSet(target *[]Field, v container.Getter, suffix []any) (bool, error) {

	if len(this.conversion) > 0 {

		return this.SetConverted(target, v, suffix)
	}

	return this.SetIterator(target, v, suffix)
}

func (this *SliceImpl[Field]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	binderT, ok := c.(*[]Field)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	ok, err := this.TypedSet(binderT, v, suffix)

	return ok, err
}
