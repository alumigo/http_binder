package binder2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/value/container"
)

type PointerImpl[Field any] struct {
	*ComposeConversion[*Field /*, *Primitive[Field]*/]
	*ComposeValidator[*Field /*, *Primitive[Field]*/]
	schema Schema[Field]
}

func Pointer[Field any](
	schema Schema[Field],
) *PointerImpl[Field] {

	result := &PointerImpl[Field]{
		ComposeConversion: &ComposeConversion[*Field]{},
		ComposeValidator:  &ComposeValidator[*Field]{},
		schema:            schema,
	}

	return result

	//return PointerWithOption(value, &ComposeOption[*Field]{})
}

//func PointerWithOption[Field any](
//	value Schema[Field],
//	option *ComposeOption[*Field],
//) *PointerImpl[Field] {
//
//	result := &PointerImpl[Field]{
//		ComposeOption: option,
//		value:        value,
//	}
//
//	result.ComposeOption.returns = result
//
//	return result
//}

//func (this *PointerImpl[T]) ForParameter(param parameter.Parameter) (Setter, bool) {
//
//	return this.TypedForParameter(param)
//}

//func (this *PointerImpl[T]) TypedForParameter(param parameter.Parameter) (Schema[*T], bool) {
//
//	schema, ok := this.schema.TypedForParameter(param)
//	if !ok {
//		return nil, false
//	}
//
//	results, ok := this.ComposeOption.ForParameter(param)
//	if !ok {
//		return nil, false
//	}
//
//	return &PointerImpl[T]{
//		schema:        schema,
//		ComposeOption: results,
//	}, true
//}

func (this *PointerImpl[Field]) AddConvertiblesRecursive(convertibles ...conversion.Convertible) {

	this.AddConvertibles(convertibles...)
	this.schema.AddConvertiblesRecursive(convertibles...)
}

func (this *PointerImpl[T]) TypedSet(target **T, v container.Getter, suffix []any) (bool, error) {

	data := *target

	if data == nil {
		data = new(T)
	}

	ok, err := this.schema.TypedSet(data, v, suffix)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return true, nil
}

func (this *PointerImpl[T]) Set(c any, v container.Getter, suffix []any) (ok bool, err error) {

	binderT, ok := c.(**T)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	return this.TypedSet(binderT, v, suffix)
}
