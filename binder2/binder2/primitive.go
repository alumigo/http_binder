package binder2

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/number/number"
	"github.com/aeralia/value/container"
)

type Primitive[Field number.Number | bool | string | rune] struct {
	//*ComposeOption[Field]
	*ComposeConversion[Field /*, *Primitive[Field]*/]
	*ComposeValidator[Field /*, *Primitive[Field]*/]
}

func NewPrimitive[Field number.Number | bool | string | rune](
	/*opts ...option.OptT[Field]*/
	opts ...OptT[Field],
) *Primitive[Field] {

	result := &Primitive[Field]{}
	result.ComposeConversion = &ComposeConversion[Field /*, *Primitive[Field]*/]{
		//returns: result,
	}
	result.ComposeValidator = &ComposeValidator[Field /*, *Primitive[Field]*/]{
		//returns: result,
	}

	OptsT[Field](opts).Apply(result)

	//result.OptionT(opts...)
	return result

	//return primitiveWithOption(&ComposeOption[Field]{})
}

//func primitiveWithOption[Field number.Number | bool | string | rune](
//	option *ComposeOption[Field, Schema[Field]],
//) *Primitive[Field] {
//
//	result := &Primitive[Field]{
//		ComposeOption: option,
//	}
//
//	result.ComposeOption.returns = result
//
//	return result
//}

//func (this *Primitive[T]) ForParameter(param parameter.Parameter) (Setter, bool) {
//
//	return this.TypedForParameter(param)
//}
//
//func (this *Primitive[T]) TypedForParameter(param parameter.Parameter) (Schema[T], bool) {
//
//	results, ok := this.ComposeOption.ForParameter(param)
//	if !ok {
//		return nil, false
//	}
//
//	return &Primitive[T]{
//		ComposeOption: results,
//	}, true
//}

func (this *Primitive[T]) Zero() (result T) {

	return result
}

func (this *Primitive[T]) TypedSet(target *T, v container.Getter, suffix []any) (bool, error) {

	cont, ok, err := container.GetPath(v, suffix...)
	if !ok || err != nil {
		return ok, err
	}

	var value T
	value, ok, err = this.Convert(cont.Get())
	if err != nil {
		return false, errors.NewWithKey(suffix, err)
	}
	if !ok {
		return ok, nil
	}

	err = this.Validate(value)
	if err != nil {
		return false, errors.NewWithKey(suffix, err)
	}

	*target = value
	return true, nil
}

func (this *Primitive[T]) Set(c any, v container.Getter, suffix []any) (ok bool, err error) {

	binderT, ok := c.(*T)
	if !ok {
		// TODO FIX
		panic("binder type error")
	}

	return this.TypedSet(binderT, v, suffix)
}
