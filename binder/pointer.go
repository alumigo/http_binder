package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/value/container"
)

type PointerImpl[Field any] struct {
	ComposeConversion[*Field]
	ComposeValidator[*Field]
	ComposeDefault[*Field]

	binder BinderT[Field]
}

func Pointer[Field any](
	binder BinderT[Field],
	opts ...Option[*Field],
) BinderT[*Field] {

	this := &PointerImpl[Field]{
		binder: binder,
	}

	result := NewWrapBase[*Field](this)

	Options[*Field](opts).Apply(result)

	return result

}

func (this *PointerImpl[Field]) ModifyConvertibleRecursive(modifier func([]conversion.Convertible) []conversion.Convertible) {

	this.ComposeConversion.ModifyConvertibleRecursive(modifier)
	this.binder.ModifyConvertibleRecursive(modifier)
}

func (this *PointerImpl[T]) extractNonNil(target **T) *T {

	data := *target

	if data == nil {
		return new(T)
	}

	return data
}

//func (this *PointerImpl[T]) ForParameter(param parameter.Parameter) (Base[T], bool) {
//
//	binder, ok := this.binder.ForParameter(param)
//	if !ok {
//		return nil, false
//	}
//
//	self := *this
//	self.binder = binder
//	return &self, true
//}

func (this *PointerImpl[T]) SetT(target **T, source container.Getter) (ok bool, err error) {

	data := this.extractNonNil(target)

	ok, err = this.binder.SetT(data, source)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return
}

func (this *PointerImpl[T]) SetDefaultT(target **T) (bool, error) {

	if this.defaults != nil && !this.defaults.IsEmpty() {

		*target = this.defaults.TypedGet()

		return true, nil
	}

	data := this.extractNonNil(target)

	ok, err := this.binder.SetDefault(data)
	if !ok || err != nil {
		return ok, err
	}

	*target = data

	return false, nil
}
