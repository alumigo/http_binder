package binder2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/errorss"

	"github.com/aeralia/value/container"
)

type MapImpl[Key comparable, Value any] struct {
	value Schema[Value]

	*ComposeConversion[map[Key]Value]
	*ComposeValidator[map[Key]Value]
}

func Map[Key comparable, Value any](
	value Schema[Value],
	opts ...OptT[map[Key]Value],
) *MapImpl[Key, Value] {

	result := &MapImpl[Key, Value]{
		value: value,
	}

	result.ComposeConversion = &ComposeConversion[map[Key]Value]{}
	result.ComposeValidator = &ComposeValidator[map[Key]Value]{}

	OptsT[map[Key]Value](opts).Apply(result)

	return result

}

func (this *MapImpl[Key, Value]) Zero() (result map[Key]Value) {

	return result
}

func (this *MapImpl[Key, Value]) AddConvertiblesRecursive(convertibles ...conversion.Convertible) {

	this.AddConvertibles(convertibles...)
	this.value.AddConvertiblesRecursive(convertibles...)
}

func (this *MapImpl[Key, Value]) SetConverted(target *map[Key]Value, v container.Getter, suffix []any) (ok bool, err error) {

	return
}

func (this *MapImpl[Key, Value]) SetIterator(target *map[Key]Value, source container.Getter, suffix []any) (ok bool, err error) {

	values := *target
	isSet := false

	if values == nil {
		values = make(map[Key]Value)
	}

	//source, ok, err = this.ComposeOption.GetValue(source, nil)
	source, ok, err = container.GetPath(source, suffix...)
	if !ok || err != nil {
		return
	}

	var sourceKeyValue container.KeyValueGetter
	sourceKeyValue, ok = source.(container.KeyValueGetter)
	if !ok {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}
	var errs []error
	for key, value := range sourceKeyValue.Iterate {

		val, _ := values[key.(Key)]
		//_ = exists

		ok, err = this.value.Set(&val, value, suffix)
		if err != nil {
			errs = append(errs, errors.NewWithKey([]any{key}, err))
			continue
			//return false, err
		}
		if !ok {
			break
		}

		isSet = true
		values[key.(Key)] = val

	}
	if len(errs) > 0 {
		return false, errorss.NewErrors(errs)
	}
	*target = values

	return isSet, nil
}

func (this *MapImpl[Key, Value]) TypedSet(target *map[Key]Value, v container.Getter, suffix []any) (bool, error) {

	if len(this.conversion) > 0 {

		return this.SetConverted(target, v, suffix)
	}

	return this.SetIterator(target, v, suffix)
}

func (this *MapImpl[Key, Value]) Set(c any, v container.Getter, suffix []any) (bool, error) {

	binderT, ok := c.(*map[Key]Value)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	return this.TypedSet(binderT, v, suffix)
}
